const API = 'https://backend-sem-project-1.onrender.com';

function getUser() {
  const u = sessionStorage.getItem('user');
  return u ? JSON.parse(u) : null;
}

function requireLogin() {
  if (!getUser()) { window.location.href = 'login.html'; }
}

function logout() {
  sessionStorage.removeItem('user');
  window.location.href = 'login.html';
}

async function buildNav(activePage) {
  const user = getUser();
  if (!user) return;

  // Fetch unread notification count
  let unreadCount = 0;
  try {
    const res = await fetch(`${API}/notifications/unread/${user.user_id}`);
    const data = await res.json();
    unreadCount = data.unread_count || 0;
  } catch (e) {}

  const bellBadge = unreadCount > 0
    ? `<span style="background:#ef4444;color:#fff;border-radius:50%;padding:1px 6px;font-size:.7rem;font-weight:700;margin-left:4px;">${unreadCount}</span>`
    : '';

  const pages = [
    { href: 'rides.html',         label: '🚗 Rides' },
    { href: 'bookings.html',      label: '📋 My Bookings' },
    { href: 'ratings.html',       label: '⭐ Ratings' },
    { href: 'notifications.html', label: `🔔 Notifications${bellBadge}` },
  ];

  const links = pages.map(p =>
    `<a href="${p.href}" ${activePage === p.href ? 'class="active"' : ''}>${p.label}</a>`
  ).join('');

  document.getElementById('nav').innerHTML = `
    <span class="brand">🎡 Share Wheel</span>
    ${links}
    <span style="margin-left:auto;color:rgba(255,255,255,0.85);font-size:.85rem;font-weight:500;">
      👤 ${user.name} <span style="opacity:0.6;">(${user.role})</span>
    </span>
    <a href="#" class="logout" onclick="logout()">Logout</a>
  `;
}

function showResponse(boxId, data, isError) {
  const box = document.getElementById(boxId);
  if (!box) return;
  box.className = 'response-box show ' + (isError ? 'error' : 'success');
  box.textContent = JSON.stringify(data, null, 2);
}

async function apiCall(method, path, body, responseBoxId) {
  try {
    const opts = {
      method,
      headers: { 'Content-Type': 'application/json' },
    };
    if (body) opts.body = JSON.stringify(body);
    const res = await fetch(API + path, opts);
    const data = await res.json();
    if (responseBoxId) showResponse(responseBoxId, data, !res.ok);
    return { ok: res.ok, data };
  } catch (err) {
    const msg = { error: 'Network error: ' + err.message };
    if (responseBoxId) showResponse(responseBoxId, msg, true);
    return { ok: false, data: msg };
  }
}
