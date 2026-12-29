package stat

import (
	"math"
	"net/http"
	"time"

	"github.com/zetaoss/zengine/goapp/app"
	statmodels "github.com/zetaoss/zengine/goapp/models/stat"
	"github.com/zetaoss/zengine/goapp/server/serverctx"
)

const (
	transferFeeUSD   = 5
	bankBuyingFactor = 0.99
	costTaxFactor    = 1.1
)

func MoneyMonthly(c *serverctx.Context) {
	pacific, _ := time.LoadLocation("America/Los_Angeles")
	now := time.Now()
	to := dailyEndInLocation(now, pacific)
	var payments []statmodels.AdSensePayment
	var costs []statmodels.GCPCost
	var rates []statmodels.ExchangeRate
	if c.DB.Migrator().HasTable("stat_exchange_rates") {
		err := c.DB.Table("stat_adsense_payments").Select("DATE_FORMAT(paid_on, '%Y-%m-%d') AS paid_on, currency, amount").
			Where("currency = ?", "USD").Order("paid_on").Find(&payments).Error
		if err == nil {
			err = c.DB.Table("stat_gcp_costs").Where("currency = ?", "KRW").Order("month").Find(&costs).Error
		}
		if err == nil {
			err = c.DB.Table("stat_exchange_rates").Find(&rates).Error
		}
		if err != nil {
			http.Error(c.W, "internal server error", http.StatusInternalServerError)
			return
		}
	}
	months := monthSlots(firstMonth(to), to)
	payload := buildMoneyPayload(months, payments, costs, rates)
	payload["partial"] = monthlyPartial(months, now, pacific)
	c.JSON(payload)
}

func buildMoneyPayload(months []string, payments []statmodels.AdSensePayment, costs []statmodels.GCPCost, rates []statmodels.ExchangeRate) app.H {
	rateOf := map[string]float64{}
	for _, r := range rates {
		rateOf[r.Month] = r.USDKRW
	}
	paidUSD, deposits := map[string]float64{}, map[string]float64{}
	first := ""
	for _, p := range payments {
		month := p.PaidOn[:len(monthLayout)]
		if first == "" {
			first = month
		}
		paidUSD[month] += p.Amount
		deposits[month] += depositKRW(p.Amount, rateOf[month])
	}
	costOf := map[string]float64{}
	for _, c := range costs {
		costOf[c.Month] = c.Cost
	}
	columns := map[string][]any{}
	for _, name := range []string{"payments", "income", "cost", "expense", "net"} {
		columns[name] = make([]any, len(months))
	}
	for i, month := range months {
		amount, paid := paidUSD[month]
		started := first != "" && month >= first
		rated := !paid || rateOf[month] > 0
		income := math.Round(deposits[month])
		if started && (paid || i < len(months)-1) {
			columns["payments"][i] = math.Round(amount*100) / 100
			if rated {
				columns["income"][i] = income
			}
		}
		if cost, ok := costOf[month]; ok {
			expense := math.Round(cost * costTaxFactor)
			columns["cost"][i] = math.Round(cost)
			columns["expense"][i] = expense
			if started && rated {
				columns["net"][i] = income - expense
			}
		}
	}
	resp := app.H{"timeslots": months}
	for name, values := range columns {
		resp[name] = values
	}
	return resp
}

func depositKRW(amountUSD, rate float64) float64 {
	return (amountUSD - transferFeeUSD) * rate * bankBuyingFactor
}
