package server

import (
	"net/http"
	"time"

	"github.com/zetaoss/zengine/goapp/models"
	"github.com/zetaoss/zengine/goapp/server/handlers/api/articletpl"
	"github.com/zetaoss/zengine/goapp/server/handlers/api/binder"
	"github.com/zetaoss/zengine/goapp/server/handlers/api/comments"
	"github.com/zetaoss/zengine/goapp/server/handlers/api/commonreport"
	"github.com/zetaoss/zengine/goapp/server/handlers/api/disambig"
	"github.com/zetaoss/zengine/goapp/server/handlers/api/internalprofile"
	"github.com/zetaoss/zengine/goapp/server/handlers/api/me"
	"github.com/zetaoss/zengine/goapp/server/handlers/api/oneline"
	"github.com/zetaoss/zengine/goapp/server/handlers/api/pagereaction"
	"github.com/zetaoss/zengine/goapp/server/handlers/api/post"
	"github.com/zetaoss/zengine/goapp/server/handlers/api/reply"
	"github.com/zetaoss/zengine/goapp/server/handlers/api/runbox"
	"github.com/zetaoss/zengine/goapp/server/handlers/api/stat"
	"github.com/zetaoss/zengine/goapp/server/handlers/api/user"
	"github.com/zetaoss/zengine/goapp/server/handlers/api/writerequest"
	"github.com/zetaoss/zengine/goapp/server/handlers/auth/login"
	"github.com/zetaoss/zengine/goapp/server/handlers/auth/social"
	"github.com/zetaoss/zengine/goapp/server/router"
	"github.com/zetaoss/zengine/goapp/server/runtime/common"
	"github.com/zetaoss/zengine/goapp/server/serverctx"
)

func RegisterRoutes(mux *http.ServeMux, serverCtx *serverctx.Context, components *common.Components) (*router.Router, error) {
	r := router.New(mux, serverCtx)

	r.GET("/api/me", me.Me, r.WithUser())
	r.GET("/api/me/avatar", me.GetAvatar, r.Unblocked())
	r.POST("/api/me/avatar", me.UpdateAvatar, r.Unblocked())
	r.GET("/api/me/gravatar/verify", me.VerifyGravatar, r.Unblocked())

	r.GET("/api/comments/recent", comments.Recent)
	r.GET("/api/comments/{pageID}", comments.List)
	r.POST("/api/comments", comments.Store, r.Unblocked())
	r.PUT("/api/comments/{id}", comments.Update, r.Owner(models.PageComment{}))
	r.DELETE("/api/comments/{id}", comments.Destroy, r.OwnerOrSysop(models.PageComment{}))

	r.GET("/api/binders", binder.Index)
	r.PUT("/api/binders/{binder}", binder.Update, r.Unblocked())
	r.GET("/api/disambigs", disambig.Index)
	r.GET("/api/article-tpl", articletpl.GetArticleTpl)
	r.GET("/api/article-tpl/enabled", articletpl.GetEnabledArticleTpl)
	r.PUT("/api/article-tpl", articletpl.PutArticleTpl, r.Sysop())

	r.GET("/api/common-report", commonreport.Index)
	r.GET("/api/common-report/{id}", commonreport.Show)
	r.POST("/api/common-report", commonreport.Store, r.Unblocked())
	r.POST("/api/common-report/{id}/clone", commonreport.Clone, r.Unblocked())
	r.POST("/api/common-report/{id}/rerun", commonreport.Rerun, r.OwnerOrSysop(models.CommonReport{}))
	r.DELETE("/api/common-report/{id}", commonreport.Destroy, r.OwnerOrSysop(models.CommonReport{}))

	r.GET("/api/internal/profiles/{id}", internalprofile.Show, r.Internal())

	r.GET("/api/reactions/page/{page}", pagereaction.Show, r.WithUser())
	r.POST("/api/reactions/page", pagereaction.Store, r.User())

	r.GET("/api/runbox/{hash}", runbox.Show)
	r.POST("/api/runbox", runbox.Store)
	r.POST("/api/runbox/{hash}/rerun", runbox.Rerun, r.Sysop())

	r.GET("/api/posts", post.Index)
	r.GET("/api/posts/recent", post.Recent)
	r.GET("/api/posts/{id}", post.Show)
	r.POST("/api/posts", post.Store, r.User())
	r.PUT("/api/posts/{id}", post.Update, r.Owner(models.ForumPost{}))
	r.DELETE("/api/posts/{id}", post.Destroy, r.OwnerOrSysop(models.ForumPost{}))

	r.GET("/api/posts/{postId}/replies", reply.Index)
	r.POST("/api/posts/{postId}/replies", reply.Store, r.User())
	r.PUT("/api/posts/{postId}/replies/{id}", reply.Update, r.Owner(models.ForumReply{}))
	r.DELETE("/api/posts/{postId}/replies/{id}", reply.Destroy, r.OwnerOrSysop(models.ForumReply{}))

	r.GET("/api/user/{userId}/stats", user.Stats)
	r.GET("/api/user/{userName}", user.Show)

	r.GET("/api/stat/cf-analytics/hourly", stat.CFHourly)
	r.GET("/api/stat/cf-analytics/daily", stat.CFDaily)
	r.GET("/api/stat/cf-analytics/monthly", stat.CFMonthly)
	r.GET("/api/stat/cf-crawlers/hourly", stat.CFCrawlersHourly)
	r.GET("/api/stat/cf-crawlers/daily", stat.CFCrawlersDaily)
	r.GET("/api/stat/cf-crawlers/monthly", stat.CFCrawlersMonthly)
	r.GET("/api/stat/ga/hourly", stat.GAHourly)
	r.GET("/api/stat/ga/daily", stat.GADaily)
	r.GET("/api/stat/ga/monthly", stat.GAMonthly)
	r.GET("/api/stat/money/monthly", stat.MoneyMonthly)
	r.GET("/api/stat/gsc/hourly", stat.GSCHourly)
	r.GET("/api/stat/gsc/index/hourly", stat.GSCIndexHourly)
	r.GET("/api/stat/gsc/index/daily", stat.GSCIndexDaily)
	r.GET("/api/stat/gsc/index/monthly", stat.GSCIndexMonthly)
	r.GET("/api/stat/gsc/daily", stat.GSCDaily)
	r.GET("/api/stat/gsc/monthly", stat.GSCMonthly)
	r.GET("/api/stat/k8s/hourly", stat.K8sHourly)
	r.GET("/api/stat/k8s/10m", stat.K8s10m)
	r.GET("/api/stat/k8s/daily", stat.K8sDaily)
	r.GET("/api/stat/k8s/monthly", stat.K8sMonthly)
	r.GET("/api/stat/mw-statistics/hourly", stat.MWHourly)
	r.GET("/api/stat/mw-statistics/daily", stat.MWDaily)
	r.GET("/api/stat/mw-statistics/monthly", stat.MWMonthly)

	r.GET("/api/onelines/recent", oneline.Recent)
	r.GET("/api/onelines", oneline.Index)
	r.POST("/api/onelines", oneline.Store, r.Unblocked())
	r.DELETE("/api/onelines/{id}", oneline.Destroy, r.User())

	r.GET("/api/write-request/count", writerequest.Count)
	r.GET("/api/write-request/todo", writerequest.IndexTodo)
	r.GET("/api/write-request/todo-top", writerequest.IndexTodoTop)
	r.GET("/api/write-request/done", writerequest.IndexDone)
	r.POST("/api/write-request", writerequest.Store, r.Unblocked())
	r.POST("/api/write-request/{id}/recommend", writerequest.Recommend, r.Unblocked())
	r.DELETE("/api/write-request/{id}", writerequest.Destroy, r.User())

	r.GET("/login", login.Redirect)

	authThrottle := r.Throttle(30, time.Minute, "auth-social")
	r.GET("/auth/redirect/{provider}", social.Redirect, authThrottle)
	r.GET("/auth/callback/{provider}", social.Callback, authThrottle)

	mux.HandleFunc("GET /healthz", healthz)
	mux.Handle("/", components.RootHandler)
	return r, nil
}

func healthz(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write([]byte("ok"))
}
