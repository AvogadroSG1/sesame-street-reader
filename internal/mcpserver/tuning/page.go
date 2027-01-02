package tuning

import (
	"bytes"
	_ "embed"
	"errors"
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
<title>Target Value tuning — Maple Library</title>
<style>
:root{color-scheme:light;--ink:#152c2a;--muted:#465d57;--line:#cddbd5;--paper:#fff;--ground:#f4f7f3;--wash:#e4f3ed;--accent:#05644f;--radius:1.05rem}
*{box-sizing:border-box}
body{margin:0;background:var(--ground);color:var(--ink);font:1rem/1.6 system-ui,sans-serif}
.mast{background:#15342e;color:#fff;padding:1rem clamp(1rem,4vw,2.7rem)}
.mast-inner,main{max-width:62rem;margin-inline:auto}
.mast-inner{display:flex;align-items:center;justify-content:space-between;gap:.45rem 1rem;flex-wrap:wrap}
.mast h1{margin:0;font-size:1.1rem;letter-spacing:-.02em}
.mast p{margin:0;color:#d5e6dc;font-size:.88rem}
main{display:grid;gap:1rem;padding:clamp(1rem,4vw,2.5rem) clamp(1rem,4vw,2.7rem) 3rem}
.card{min-width:0;background:var(--paper);border:1px solid var(--line);border-radius:var(--radius);padding:clamp(1rem,3vw,2rem);box-shadow:0 .4rem 1.4rem rgb(21 44 42 / .06)}
.reader{max-width:68ch;margin-inline:auto}
.reader h1,.reader h2,.reader h3{line-height:1.25;text-wrap:balance}
.reader h1{font-family:Georgia,serif;font-size:clamp(1.7rem,5vw,2.4rem);margin-top:.3rem}
.reader p{margin-block:1rem}
.label{margin:0;color:var(--accent);font-size:.78rem;font-weight:800;letter-spacing:.12em;text-transform:uppercase}
.notice{margin:0;padding:.85rem 1rem;border:1px solid #b8dacf;border-radius:.65rem;background:var(--wash)}
.notice[hidden],#transport-status[hidden],#reader-panel[hidden],#nudge-panel[hidden],#measurement-details[hidden],#abandon-approval[hidden]{display:none}
.actions{display:flex;align-items:center;justify-content:space-between;gap:1rem;flex-wrap:wrap;border-top:1px solid var(--line);margin-top:1.75rem;padding-top:1.25rem}
.actions p{margin:0;color:var(--muted);font-size:.9rem}
button{min-height:2.75rem;padding:.65rem 1rem;border:1px solid var(--accent);border-radius:.55rem;background:var(--accent);color:#fff;font:inherit;font-weight:700;cursor:pointer}
button:hover:not(:disabled){background:#064e3e}
button.secondary{background:var(--paper);color:var(--accent)}
button:disabled{opacity:.55;cursor:not-allowed}
:focus-visible{outline:3px solid var(--accent);outline-offset:3px}
.nudge{display:grid;gap:.7rem}
.nudge label{font-weight:700}
textarea{width:100%;min-height:6rem;padding:.7rem;border:1px solid var(--line);border-radius:.45rem;background:var(--paper);color:var(--ink);font:inherit;resize:vertical}
details{margin-top:1.2rem;border-top:1px solid var(--line);padding-top:.8rem}
summary{width:max-content;max-width:100%;font-weight:700;cursor:pointer;text-underline-offset:.2em}
.measurement-grid{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:1rem;margin-top:.8rem}
.measurement-grid section{min-width:0}
.measurement-grid h2{font-size:1rem}
pre{max-width:100%;overflow:auto;padding:.75rem;border-radius:.45rem;background:var(--ground);font: .85rem/1.5 ui-monospace,monospace;white-space:pre-wrap;overflow-wrap:anywhere}
@media(max-width:36rem){.actions{align-items:stretch}.actions button,.actions form{width:100%}.measurement-grid{grid-template-columns:1fr}}
@media(prefers-reduced-motion:reduce){*,*::before,*::after{scroll-behavior:auto!important;animation:none!important;transition:none!important}}
</style>
</head>
<body>
<header class="mast"><div class="mast-inner"><h1>Sesame Street Reader</h1><p>Target Value tuning · Maple Library</p></div></header>
<main>
<p id="session-status" class="notice" role="status" aria-live="polite" aria-atomic="true">Connecting to this tuning session.</p>
<p id="transport-status" class="notice" role="status" aria-live="polite" aria-atomic="true" hidden></p>
<section id="reader-panel" class="card" aria-label="Maple Library reading document" hidden>
<p id="version-label" class="label">Original</p>
<article id="reader" class="reader" aria-label="Maple Library document">{{.Article}}</article>
<div class="actions">
<button id="request-rewrite" class="primary" type="button">Request rewrite</button>
<button id="abandon-approval" class="secondary" type="button" hidden>Abandon setup approval</button>
<form method="post" action="/close?token={{.Token}}"><button class="secondary" type="submit">Close tuning session</button></form>
<p>Nothing is written to User Preferences or Project Config by this page.</p>
</div>
<section id="nudge-panel" class="notice nudge" aria-labelledby="nudge-label" hidden>
<label id="nudge-label" for="chat-nudge">Message for your writing agent</label>
<textarea id="chat-nudge" rows="4" readonly></textarea>
<button id="copy-nudge" type="button">Copy chat nudge</button>
<p id="copy-feedback" class="copy-feedback" role="status" aria-live="polite" aria-atomic="true" hidden></p>
</section>
<details id="measurement-details" hidden>
<summary>Goals and measured scores</summary>
<div class="measurement-grid">
<section aria-labelledby="goals-heading"><h2 id="goals-heading">Goals</h2><pre id="goals-data"></pre></section>
<section aria-labelledby="scores-heading"><h2 id="scores-heading">Measured scores</h2><pre id="scores-data"></pre></section>
</div>
</details>
</section>
</main>
<script>
(() => {
  const status = document.getElementById('session-status');
  const transportStatus = document.getElementById('transport-status');
  const panel = document.getElementById('reader-panel');
  const reader = document.getElementById('reader');
  const version = document.getElementById('version-label');
  const requestButton = document.getElementById('request-rewrite');
  const abandonButton = document.getElementById('abandon-approval');
  const nudgePanel = document.getElementById('nudge-panel');
  const nudge = document.getElementById('chat-nudge');
  const nudgeLabel = document.getElementById('nudge-label');
  const copyFeedback = document.getElementById('copy-feedback');
  const details = document.getElementById('measurement-details');
  let ended = false;
  let requestPending = false;
  let activeApprovalID = '';
  let copyAttempt = 0;
  let nudgeVersion = 0;
  let events;

  const announce = (message) => { status.textContent = message; };
  const setPending = (pending) => {
    requestPending = pending;
    requestButton.disabled = pending || ended;
  };

  const clearTransport = () => {
    transportStatus.textContent = '';
    transportStatus.hidden = true;
  };
  const reportTransport = (message) => {
    transportStatus.textContent = message;
    transportStatus.hidden = false;
  };

  const clearCopyFeedback = () => {
    copyAttempt++;
    nudgeVersion++;
    copyFeedback.textContent = '';
    copyFeedback.hidden = true;
  };
  const showTry = (attempt) => {
    if (typeof attempt.html !== 'string' || typeof attempt.markdown !== 'string') return;
    // The server rendered Markdown with Goldmark's safe defaults before publishing it.
    reader.innerHTML = attempt.html;
    version.textContent = 'Rewrite';
    details.hidden = false;
    document.getElementById('goals-data').textContent = JSON.stringify(attempt.goals || {}, null, 2);
    document.getElementById('scores-data').textContent = JSON.stringify(attempt.scores || {}, null, 2);
  };
  const applyState = (state) => {
    clearTransport();
    clearCopyFeedback();
    if (state.status === 'selected') {
      showTry(state);
      return;
    }
    activeApprovalID = state.status === 'approval_required' && typeof state.approval_id === 'string'
      ? state.approval_id
      : '';
    abandonButton.hidden = !activeApprovalID;
    abandonButton.disabled = !activeApprovalID;
    if (state.status === 'measured') showTry(state);
    switch (state.status) {
      case 'ready':
        setPending(false);
        nudgePanel.hidden = true;
        announce(version.textContent === 'Rewrite'
          ? 'Ready for another rewrite request. The last published rewrite remains selected.'
          : 'The Maple Library Original is ready. Request a rewrite when you are ready.');
        break;
      case 'listening':
        setPending(false);
        nudgePanel.hidden = true;
        announce('Listening for your writing agent.');
        break;
      case 'queued':
        setPending(true);
        nudgeLabel.textContent = 'Message for your writing agent';
        nudge.value = state.chat_nudge || '';
        nudgePanel.hidden = !nudge.value;
        announce('Your request is queued. Copy the chat nudge and paste it into your writing-agent conversation.');
        break;
      case 'assigned':
        setPending(true);
        nudgeLabel.textContent = 'Optional recovery message if your agent stops responding';
        nudge.value = state.recovery_nudge || '';
        nudgePanel.hidden = !nudge.value;
        announce('Your writing agent has received the rewrite request.');
        break;
      case 'measuring':
        setPending(true);
        nudgePanel.hidden = true;
        announce('Rewrite in progress (pass ' + state.pass + ' of 3).');
        break;
      case 'approval_required':
        setPending(true);
        nudgePanel.hidden = true;
        announce('Your writing agent needs setup approval in its MCP host before measurement can continue.');
        break;
      case 'approval_abandoned':
        setPending(false);
        nudgePanel.hidden = true;
        announce(state.message || 'This rewrite was abandoned. The page did not grant setup approval. Request a fresh rewrite when you are ready.');
        break;
      case 'publish_rejected':
        setPending(false);
        nudgePanel.hidden = true;
        announce(state.message || 'The result could not be returned. Your writing agent may retry the same pass, or you can request a fresh rewrite.');
        break;
      case 'failed':
        setPending(false);
        nudgePanel.hidden = true;
        announce(state.message || 'The rewrite could not be measured. Request a fresh rewrite or ask your agent to retry.');
        break;
      case 'measured':
        setPending(false);
        nudgePanel.hidden = true;
        announce('Rewrite published. Goals and measured scores are shown separately.');
        break;
    }
  };

  const finishSession = (message) => {
    ended = true;
    setPending(true);
    abandonButton.hidden = true;
    abandonButton.disabled = true;
    clearCopyFeedback();
    panel.hidden = true;
    clearTransport();
    announce(message);
    events.close();
  };
  const connectEvents = () => {
    const stream = new EventSource('/events' + window.location.search);
    events = stream;
    stream.addEventListener('ready', () => {
      if (events !== stream || ended) return;
      panel.hidden = false;
      clearTransport();
    });
    stream.addEventListener('tuning', (event) => {
      if (events !== stream || ended) return;
      try { applyState(JSON.parse(event.data)); } catch (_) {}
    });
    stream.addEventListener('ended', () => {
      if (events !== stream || ended) return;
      finishSession('This tuning session has ended. You can close this tab.');
    });
    stream.onmessage = (event) => {
      if (events !== stream || ended) return;
      if (event.data === 'Session replaced') {
        finishSession('Session replaced. This tuning session is no longer active. You can close this tab.');
      }
    };
    stream.onerror = () => {
      if (events !== stream || ended) return;
      if (stream.readyState === EventSource.CLOSED) {
        finishSession('This tuning session is no longer active. You can close this tab.');
        return;
      }
      reportTransport('Connection interrupted. Trying to reconnect to this tuning session.');
    };
  };
  const refreshEventSnapshot = () => {
    if (ended) return;
    events.close();
    connectEvents();
  };
  connectEvents();

  requestButton.addEventListener('click', async () => {
    if (requestPending || ended) return;
    clearTransport();
    clearCopyFeedback();
    setPending(true);
    nudgePanel.hidden = true;
    announce('Sending your rewrite request.');
    try {
      const response = await fetch('/rewrite' + window.location.search, {
        method: 'POST',
        headers: {'Content-Type': 'application/json'},
        credentials: 'same-origin',
        body: JSON.stringify({goals: {}})
      });
      if (response.status === 202) {
        clearTransport();
        return;
      }
      if (response.status === 410) {
        finishSession('This tuning session has ended. You can close this tab.');
        return;
      }
      if (response.status === 403) {
        reportTransport('This tuning session is no longer accepting requests.');
        return;
      }
      reportTransport('The rewrite request was not confirmed. Restoring the current workflow.');
      refreshEventSnapshot();
    } catch (_) {
      reportTransport('The rewrite request could not be confirmed. Restoring the current workflow.');
      refreshEventSnapshot();
    }
  });
  abandonButton.addEventListener('click', async () => {
    if (ended || abandonButton.hidden || abandonButton.disabled) return;
    abandonButton.disabled = true;
    clearTransport();
    try {
      const response = await fetch('/abandon' + window.location.search, {
        method: 'POST',
        headers: {'Content-Type': 'application/json'},
        credentials: 'same-origin',
        body: JSON.stringify({approval_id: activeApprovalID})
      });
      if (response.status === 202) {
        clearTransport();
        return;
      }
      if (response.status === 410) {
        finishSession('This tuning session has ended. You can close this tab.');
        return;
      }
      if (response.status === 403) {
        reportTransport('This tuning session is no longer accepting requests.');
        return;
      }
      reportTransport('The setup approval was not abandoned. Restoring the current workflow.');
      refreshEventSnapshot();
    } catch (_) {
      reportTransport('The setup approval could not be confirmed. Restoring the current workflow.');
      refreshEventSnapshot();
    }
  });
  document.getElementById('copy-nudge').addEventListener('click', async () => {
    if (!nudge.value || nudgePanel.hidden || ended) return;
    clearCopyFeedback();
    const value = nudge.value;
    const attempt = ++copyAttempt;
    const revision = nudgeVersion;
    const isCurrent = () =>
      attempt === copyAttempt &&
      revision === nudgeVersion &&
      !ended &&
      !nudgePanel.hidden &&
      nudge.value === value;
    const feedback = (message) => {
      if (!isCurrent()) return;
      copyFeedback.textContent = message;
      copyFeedback.hidden = false;
    };
    try {
      await navigator.clipboard.writeText(value);
      feedback('Chat nudge copied. Paste it into your writing-agent conversation.');
    } catch (_) {
      if (!isCurrent()) return;
      nudge.focus();
      nudge.select();
      let copied = false;
      try { copied = document.execCommand('copy'); } catch (_) {}
      feedback(copied
        ? 'Chat nudge copied. Paste it into your writing-agent conversation.'
        : 'Chat nudge selected. Copy it and paste it into your writing-agent conversation.');
    }
  });
})();
</script>
</body>
</html>`))
)

const maxRenderedArticleBytes = 2 << 20

// RenderMarkdown converts untrusted Markdown with Goldmark's safe HTML defaults.
func RenderMarkdown(markdown string) (string, error) {
	var rendered bytes.Buffer
	if err := goldmark.New().Convert([]byte(markdown), &rendered); err != nil {
		return "", err
	}
	if rendered.Len() > maxRenderedArticleBytes {
		return "", errors.New("rendered Markdown exceeds the page limit")
	}
	return rendered.String(), nil
}

// renderMapleArticle returns the safe HTML rendered from the embedded Original.
func renderMapleArticle(markdown string) (template.HTML, error) {
	rendered, err := RenderMarkdown(markdown)
	if err != nil {
		return "", err
	}
	return template.HTML(rendered), nil
}

type pageData struct {
	Article template.HTML
	Token   string
}
