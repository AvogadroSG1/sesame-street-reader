package tuning

import (
	"bytes"
	_ "embed"
	"html/template"

	"github.com/yuin/goldmark"
)

//go:embed maple-library.md
var mapleMarkdown string

var (
	mapleArticle, mapleArticleErr = renderMapleArticle(mapleMarkdown)
	pageTemplate                  = template.Must(template.New("maple-library").Parse(`<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="referrer" content="strict-origin">
<title>Booking a study room at Maple Library</title>
<style>
:root{color-scheme:light;--ink:#152c2a;--muted:#465d57;--line:#cddbd5;--paper:#fff;--ground:#f4f7f3;--wash:#e4f3ed;--accent:#05644f;--radius:1.05rem}
*{box-sizing:border-box}
body{margin:0;background:var(--ground);color:var(--ink);font:1rem/1.6 system-ui,sans-serif}
.mast{background:#15342e;color:#fff;padding:1rem clamp(1rem,4vw,2.7rem)}
.mast-inner,main{max-width:58rem;margin-inline:auto}
.mast-brand{margin:0;color:#adf0d8;font-size:.78rem;font-weight:800;letter-spacing:.12em;text-transform:uppercase}
.mast p{margin:.35rem 0 0;color:#d5e6dc}
main{padding:clamp(1rem,4vw,2.5rem) clamp(1rem,4vw,2.7rem) 3rem}
.card{background:var(--paper);border:1px solid var(--line);border-radius:var(--radius);padding:clamp(1rem,3vw,2rem);box-shadow:0 .4rem 1.4rem rgb(21 44 42 / .06)}
article{max-width:68ch;margin-inline:auto}
article h1,article h2,article h3{line-height:1.25;text-wrap:balance}
article h1{font-family:Georgia,serif;font-size:clamp(1.7rem,5vw,2.4rem);margin-top:.3rem}
article p{margin-block:1rem}
.label{margin:0;color:var(--accent);font-size:.78rem;font-weight:800;letter-spacing:.12em;text-transform:uppercase}
.actions{display:flex;align-items:center;justify-content:space-between;gap:1rem;flex-wrap:wrap;border-top:1px solid var(--line);margin-top:1.75rem;padding-top:1.25rem}
.actions p{margin:0;color:var(--muted);font-size:.9rem}
button{min-height:2.75rem;padding:.65rem 1rem;border:1px solid var(--accent);border-radius:.55rem;background:var(--accent);color:#fff;font:inherit;font-weight:700;cursor:pointer}
button:hover{background:#064e3e}
:focus-visible{outline:3px solid var(--accent);outline-offset:3px}
.notice{margin-bottom:1rem;padding:.85rem 1rem;border:1px solid #b8dacf;border-radius:.65rem;background:var(--wash)}
.notice[hidden]{display:none}
@media(max-width:36rem){.actions{align-items:stretch}.actions form,.actions button{width:100%}}
@media(prefers-reduced-motion:reduce){*,*::before,*::after{scroll-behavior:auto!important;animation:none!important;transition:none!important}}
</style>
</head>
<body>
<header class="mast"><div class="mast-inner"><p class="mast-brand">Sesame Street Reader</p><p>Read the shipped Original</p></div></header>
<main>
<div id="session-status" class="notice" role="status" aria-live="polite">Connecting to this tuning session.</div>
<section id="session-preview" class="card" aria-label="Maple Library Original" hidden>
<p class="label">Original</p>
<article>{{.Article}}</article>
<div class="actions">
<form method="post" action="/close?token={{.Token}}"><button type="submit">Close tuning session</button></form>
<p>Nothing is saved by this page.</p>
</div>
</section>
</main>
<script>
(() => {
  const status = document.getElementById('session-status');
  const preview = document.getElementById('session-preview');
  const events = new EventSource('/events' + window.location.search);
  let ended = false;
  events.addEventListener('ready', () => {
    if (ended) return;
    preview.hidden = false;
    status.hidden = true;
  });
  events.onmessage = (event) => {
    if (event.data === 'Session replaced') {
      ended = true;
      preview.hidden = true;
      status.textContent = 'Session replaced. This tuning session is no longer active. You can close this tab.';
      status.hidden = false;
      events.close();
    }
  };
  events.onerror = () => {
    ended = true;
    events.close();
    preview.hidden = true;
    status.textContent = 'Connection to this tuning session ended. You can close this tab.';
    status.hidden = false;
  };
})();
</script>
</body>
</html>`))
)

// renderMapleArticle uses Goldmark's safe defaults for the embedded sample.
func renderMapleArticle(markdown string) (template.HTML, error) {
	var rendered bytes.Buffer
	if err := goldmark.New().Convert([]byte(markdown), &rendered); err != nil {
		return "", err
	}
	return template.HTML(rendered.String()), nil
}

type pageData struct {
	Article template.HTML
	Token   string
}
