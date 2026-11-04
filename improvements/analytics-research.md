# Simple analytics for a personal blog

**Recommendation: use GoatCounter’s hosted service, with one production-only script in the shared page template.** It is the best match for a small weblog that needs readership counts and popular posts without another application or database to maintain. Umami Cloud is the strongest alternative if dashboard appearance matters more; Cloudflare Web Analytics is an option if open source is optional.

## What is worth measuring

Start with visits over time, visits to each post, and referring websites. These answer whether readership is growing, which writing attracts interest, and how readers discover the blog. Country and device breakdowns are optional. A private hosted dashboard is sufficient; building an admin area into the blog would add authentication and maintenance for little benefit.

“People”, “visits”, “pageviews” and “requests” are different measurements. One reader can generate several pageviews and dozens of image requests. Neither a privacy-focused tracker nor server logs can reliably identify an exact number of human beings. Comparisons within the same tool are more useful than expecting different products to agree.

GoatCounter normally deduplicates visits to the same page within a session, rather than counting every reload. Its documentation describes a session mapping held in memory for up to eight hours; counting every pageview is an optional setting. A reader visiting several posts is therefore not several different people, even though they contribute to each post’s figures. [^1]

## Shortlist

| Option | Open source? | Free service or software | What it adds to this blog | Assessment |
|---|---|---|---|---|
| GoatCounter hosted | Yes | Free hosted service for reasonable public usage, supported by donations | Small browser script; hosted dashboard | Best match for simplicity |
| Umami Cloud Hobby | Core application: yes, MIT | $0/month; 100,000 events/month; one website; six months of history | Browser script; hosted dashboard | Strong alternative with a richer interface |
| Cloudflare Web Analytics | Not an open-source, self-hostable analytics service | Free hosted service | Browser beacon, potentially injected at the CDN | Convenient, but check regional collection and retention |
| Plausible Community Edition | Yes, AGPL | Software free; hosting is separate | Analytics service and operational maintenance | More infrastructure than this task warrants |
| Matomo Community | Yes | Self-hosted community software free; cloud service paid | Separate analytics installation | Broad capability, unnecessary scope here |
| GoAccess | Yes, MIT | Free log-analysis software | Log collection, filtering and report generation | Useful for request analysis, less suitable as the main readership dashboard |

Pricing and availability were checked on 8 September 2026. Free hosted service, free software, and zero ongoing infrastructure cost are separate claims. Sources: GoatCounter [^2], Umami [^3][^4], Cloudflare [^5], Plausible [^6], Matomo [^7], GoAccess [^8].

## Why GoatCounter is the first choice

The project focuses on basic readership analytics, provides a hosted service and allows self-hosting later. Its published features include page statistics, referrers, optional browser/location information and data export. The project estimates approximately 3.5 KB of added script data. This supports a modest integration rather than an analytics subsystem inside the Go application. [^9]

The free hosted policy explicitly covers personal sites and small-to-medium businesses, while excluding very large usage such as millions of daily pageviews. It is a fair-use policy rather than a precise monthly quota or promise of unlimited service forever. The terms are dated January 2020 but remain the linked terms and agree with the current homepage. They also require initial registration to be performed manually by a human. [^2]

Privacy defaults are restrained. The policy describes aggregate tables, with optional individual pageview storage disabled by default. Visitor tracking does not write cookies or browser storage. IP and browser information are processed temporarily to identify sessions; saying that no processing happens would be inaccurate. Hosted data is stored in Finland and Germany. Retain aggregate defaults and disable optional breakdowns if they are not useful. [^10]

The trade-off is a plain dashboard and dependence on a small, donation-supported service. The public documentation reviewed does not establish a contractual perpetual-retention guarantee. If historical numbers become valuable, export them periodically rather than treating any free service as the only archive. This is an operational recommendation, not evidence that data currently expires after a particular period.

## When Umami is the better choice

Umami’s open-source application is MIT-licensed and offers a broader analytics interface. Self-hosting requires Node.js and PostgreSQL. Using its cloud service avoids maintaining those components. [^4]

The Hobby plan currently includes 100,000 monthly events, one website and six months’ retention. Pro starts at $20/month. The pricing FAQ describes billed additional events generally, but does not clearly explain Hobby-specific over-limit behaviour; the table lists additional-event rates for paid plans. Confirm that detail before relying on a guaranteed hard spending cap. Six months of retained history is a practical drawback for comparing an annual cycling season or a post’s performance a year later. [^3]

For scale, an illustrative 10,000 readers viewing three pages each would produce roughly 30,000 pageview events, before reloads or separately tracked actions. This is arithmetic, not a forecast of actual readership or a promise about billing. Tracking only pageviews keeps usage easier to understand.

## Cloudflare: convenient, with relevant limitations

Web Analytics is a free client-side product. It can work without moving DNS or using the proxy. It should not be confused with edge request analytics, which also sees non-browser traffic. [^5][^11]

Cloudflare defines a visit around arrival from another hostname or a direct link. It is not a persistent count of distinct people. [^12] Its FAQ currently states six months of accessible data, seven days of unsampled beacon storage, and aggregation/sampling after that. The dashboard may also sample queries. Custom events and UTM parameters are not currently supported according to that FAQ. [^13]

A significant configuration detail for a UK blog: Cloudflare’s RUM documentation says free customers receive automatic RUM with EU traffic excluded. Its exclusion list includes GB as well as Ireland and other European countries. Verify the actual account setting before using the numbers to judge readership. This is a documented configuration behaviour, not a claim that every Cloudflare analytics installation excludes those readers. [^14]

Cloudflare can make sense if avoiding another account is the strongest preference. It is a weaker fit when open-source ownership and long-term readership comparisons are priorities.

## What other bloggers do

These are firsthand examples, not a representative market-share survey. Their experiences inform the maintenance and usability assessment; current product limits above come from the vendors.

- **Eli Bendersky, February 2023:** moved from Google Analytics to self-hosted GoatCounter to answer the same basic questions: traffic over time, popular pages and referrers. His account demonstrates that this tool serves established technical weblogs. [^15]
- **Edmund Miller, April–May 2024:** compared GoatCounter, Umami and paid alternatives for personal websites. His update notes that GoatCounter’s multiple-site support resolved his main complaint. This is useful historical experience, not a source for current prices. [^16]
- **rogs, February 2026:** added self-hosted Umami to learn which posts readers find useful, explicitly choosing to operate the infrastructure himself. It illustrates the control-versus-maintenance choice rather than proving self-hosting is cheapest. [^17]
- **Rémi Peyronnet, March 2026:** compared several collectors and selected Umami Cloud for its interface and lack of infrastructure maintenance. He observed materially different counts between products. The comparison covered a short period on one website; it does not establish a universal accuracy ranking. [^18]

The common approach in these examples is a small collector and an existing dashboard. The decision is generally whether to accept a hosted provider or take responsibility for the analytics service.

## Why not add a counter to Cloud Run?

A global Go variable would reset when its instance stopped, and separate instances would have separate counts. A local database file in the container would not solve persistence: Cloud Run’s writable filesystem is in memory and does not survive instance termination. Durable analytics would require additional storage and coordination. [^19]

A hosted browser collector instead sends analytics to its own service. In that proposed architecture, the blog’s Cloud Run instance does not execute an additional analytics handler or store each visit. The page receives a small script reference, while the provider handles collection and reporting. This avoids an analytics-driven database bill; it does not change the existing cost of serving pages and photos.

GoAccess is attractive when access logs already exist and request statistics are the goal. It generates terminal or HTML reports from logs. [^8] For this site it would require a deliberate log pipeline and filtering. If HTML is served from a CDN cache, the origin does not receive that request; image hits and automated requests also need separating from page readership. These are architectural reasons to prefer a browser collector here. They are not a measurement of the current CDN cache-hit rate. [^11]

Plausible CE and Matomo are valid choices for someone who wants to operate analytics infrastructure. Plausible explicitly distinguishes its free software from the server, backup and maintenance responsibilities of self-hosting. Those responsibilities are disproportionate to the present requirement. [^6][^7]

## Minimal integration for this repository

The proposed implementation should be deliberately small:

1. Create a GoatCounter account manually and keep the dashboard private.
2. Store the public collection endpoint in configuration.
3. Add the asynchronous collector once to `view/layout/app.templ`, restricted to the production site.
4. Collect page visits only. Keep click events, downloads and outbound Komoot tracking out of the first version.
5. Exclude the owner’s browser using the supported setting and confirm local preview traffic does not count.
6. Verify a visit to a published post appears, and verify blocked analytics does not prevent the page loading.

The official setup is a single script tag; no Go SDK or custom database is required. [^20] GoatCounter documents owner exclusion and production-host gating, and ignores localhost by default unless explicitly enabled. [^21]

One site-specific detail needs an explicit choice: the homepage and `/blog` currently share the blog canonical URL. GoatCounter uses a same-domain canonical URL when available. Leaving that default would merge those views; setting the tracked path to `location.pathname` would keep `/` and `/blog` separate while excluding query strings. Post anchors such as `#main-content` should not create separate pages. Use the pathname option if “which page was visited” is the priority. [^22]

The first useful dashboard review is simple: compare recent visits, look at the most-read posts, and inspect known referrers. Missing referrers do not necessarily mean someone typed the address. GoatCounter also acknowledges that ad blockers suppress counts and that bot filtering is imperfect. Use the figures as directional evidence about readership, not an exact census. [^23]

## Sources

All sources accessed 8 September 2026. Undated pages are current documentation or product pages as accessed.

[^1]: GoatCounter. [Sessions and visitors](https://www.goatcounter.com/help/sessions).
[^2]: GoatCounter. [Terms of use](https://www.goatcounter.com/help/terms), 16 January 2020; current linked terms.
[^3]: Umami. [Pricing](https://umami.is/pricing), including the event-limit FAQ; hosted-plan details.
[^4]: Umami Software. [Umami repository](https://github.com/umami-software/umami); licence and installation requirements.
[^5]: Cloudflare. [About Web Analytics](https://developers.cloudflare.com/web-analytics/about/), updated 17 April 2026.
[^6]: Plausible. [Self-hosted web analytics](https://plausible.io/self-hosted-web-analytics); CE/cloud distinction and operational responsibilities.
[^7]: Matomo. [Pricing and hosting options](https://matomo.org/pricing/).
[^8]: GoAccess. [Visual Web Log Analyzer](https://goaccess.io/), page modified 26 February 2026.
[^9]: GoatCounter. [Project overview](https://www.goatcounter.com/); features, hosted option and script size.
[^10]: GoatCounter. [Privacy policy](https://www.goatcounter.com/help/privacy), 8 June 2025.
[^11]: Cloudflare. [A quick overview of Cloudflare Analytics](https://developers.cloudflare.com/analytics/faq/about-analytics/); request versus browser analytics.
[^12]: Cloudflare. [High-level metrics](https://developers.cloudflare.com/web-analytics/data-metrics/high-level-metrics/), updated 16 April 2026.
[^13]: Cloudflare. [Web Analytics FAQ](https://developers.cloudflare.com/web-analytics/faq/); retention, sampling and unsupported features.
[^14]: Cloudflare. [RUM beacon for Web Analytics](https://developers.cloudflare.com/speed/observatory/rum-beacon/), updated 30 June 2026; regional exclusion setting.
[^15]: Eli Bendersky. [Using GoatCounter for blog analytics](https://eli.thegreenplace.net/2023/using-goatcounter-for-blog-analytics.html), 25 February 2023.
[^16]: Edmund Miller. [Personal Site Analytics in 2024](https://edmundmiller.dev/posts/personal-analytics/), 9 April 2024, updated 9 May 2024.
[^17]: rogs. [Adding analytics to my blog](https://rogs.me/2026/02/adding-analytics-to-my-blog/), 18 February 2026.
[^18]: Rémi Peyronnet. [Compare some free web analytics and migrate from Piwik Pro to Umami](https://www.lprp.fr/2026/03/compare-some-free-web-analytics-and-migrate-from-piwik-to-umami/), 15 March 2026; firsthand account labelled by its author as AI-assisted.
[^19]: Google Cloud. [Cloud Run container runtime contract](https://docs.cloud.google.com/run/docs/container-contract#file_system); filesystem persistence and scaling.
[^20]: GoatCounter. [Getting started](https://www.goatcounter.com/help/start).
[^21]: GoatCounter. [Prevent tracking my own pageviews](https://www.goatcounter.com/help/skip-dev).
[^22]: GoatCounter. [Control the path sent to GoatCounter](https://www.goatcounter.com/help/path).
[^23]: GoatCounter. [FAQ](https://www.goatcounter.com/help/faq); referrers, blockers and bot filtering.
