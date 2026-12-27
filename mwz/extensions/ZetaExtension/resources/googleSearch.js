const section = document.getElementById('zeta-google-search');

function hide() {
	section.hidden = true;
}

function load() {
	const target = section.querySelector('.zeta-google-search-results');
	const name = 'zeta-google-search';
	const timer = setTimeout(hide, 15000);

	window.__gcse = {
		parsetags: 'explicit',
		searchCallbacks: {
			web: {
				ready(gname, query, promotions, results) {
					clearTimeout(timer);
					section.hidden = !results || results.length === 0;
				},
			},
		},
		initializationCallback() {
			target.textContent = '';
			const api = window.google.search.cse.element;
			api.render({
				div: target,
				tag: 'searchresults-only',
				gname: name,
				attributes: { autoSearchOnLoad: false, enableHistory: false, linkTarget: '', overlayResults: false },
			});
			api.getElement(name).execute(section.dataset.query);
		},
	};

	const script = document.createElement('script');
	script.src = 'https://cse.google.com/cse.js?cx=' + encodeURIComponent(section.dataset.engineId);
	script.async = true;
	script.onerror = () => {
		clearTimeout(timer);
		hide();
	};
	document.head.append(script);
}

if (section) {
	const observer = new IntersectionObserver((entries) => {
		if (entries.some((entry) => entry.isIntersecting)) {
			observer.disconnect();
			load();
		}
	}, { rootMargin: '300px' });
	observer.observe(section);
}
