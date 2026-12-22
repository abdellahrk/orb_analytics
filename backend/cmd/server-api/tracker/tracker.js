(() => {
  const script = document.currentScript;
  const siteId = script?.dataset.siteId;

  if (!siteId) return;

  const sessionKey = `analytics_session_${siteId}`;

  let sessionId = sessionStorage.getItem(sessionKey);

  if (!sessionId) {
    sessionId = crypto.randomUUID();
    sessionStorage.setItem(sessionKey, sessionId);
  }

  const event = {
    eventType: "page_view",
    url: location.href,
    referrer: document.referrer,
    sessionId
  };

  fetch("http://localhost:3000/api/events", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    credentials: "omit",
    keepalive: true,
    body: JSON.stringify({ siteId, ...event })
  });
})();
