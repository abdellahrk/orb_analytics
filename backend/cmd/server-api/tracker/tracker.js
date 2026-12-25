(() => {
  const script = document.currentScript;
  const siteId = script?.dataset.siteId;
  const publicKey = script?.dataset.publicKey;

  if (!publicKey) return;

  const sessionKey = `analytics_session_${publicKey}`;

  let sessionId = sessionStorage.getItem(sessionKey);

  if (!sessionId) {
    sessionId = crypto.randomUUID();
    sessionStorage.setItem(sessionKey, sessionId);
  }

  const event = {
    publicKey,
    eventType: "page_view",
    url: location.href,
    referrer: document.referrer,
    sessionId
  };

  fetch("https://analytics.test/api/events/new", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    credentials: "omit",
    keepalive: true,
    body: JSON.stringify(event)
  });
})();
