const API = 'https://backend-sem-project-1.onrender.com';
const WHEEL_SVG = `<svg viewBox="0 0 20 20" fill="none">
  <circle cx="10" cy="10" r="6.5" stroke="rgba(255,255,255,.9)" stroke-width="1.3" fill="none"/>
  <circle cx="10" cy="10" r="1.6" fill="white"/>
  <line x1="10" y1="3.5" x2="10" y2="16.5" stroke="rgba(255,255,255,.65)" stroke-width="1.1"/>
  <line x1="3.5" y1="10" x2="16.5" y2="10" stroke="rgba(255,255,255,.65)" stroke-width="1.1"/>
  <line x1="5.4" y1="5.4" x2="14.6" y2="14.6" stroke="rgba(255,255,255,.65)" stroke-width="1.1"/>
  <line x1="14.6" y1="5.4" x2="5.4" y2="14.6" stroke="rgba(255,255,255,.65)" stroke-width="1.1"/>
</svg>`;

// ── TOAST ──────────────────────────────────────────────
function toast(msg, type = 'info') {
  let c = document.getElementById('toast-container');
  if (!c) { c = document.createElement('div'); c.id = 'toast-container'; document.body.appendChild(c); }
  const icons = { success: '✓', error: '✕', info: 'ℹ' };
  const el = document.createElement('div');
  el.className = `toast ${type}`;
  el.innerHTML = `<span class="toast-icon">${icons[type]}</span><span class="toast-msg">${msg}</span>`;
  c.appendChild(el);
  setTimeout(() => { el.classList.add('out'); setTimeout(() => el.remove(), 300); }, 4000);
}

// ── AUTH ───────────────────────────────────────────────
function getUser() {
  const u = sessionStorage.getItem('sw_user');
  return u ? JSON.parse(u) : null;
}
function setUser(u) { sessionStorage.setItem('sw_user', JSON.stringify(u)); }
function logout() { sessionStorage.removeItem('sw_user'); window.location.href = '../login.html'; }

// ── GUARDS ────────────────────────────────────────────
function requireDriver() {
  const u = getUser();
  if (!u) { window.location.href = '../login.html'; return; }
  if (u.role !== 'driver') { window.location.href = '../passenger/home.html'; }
}
function requirePassenger() {
  const u = getUser();
  if (!u) { window.location.href = '../login.html'; return; }
  if (u.role !== 'passenger') { window.location.href = '../driver/rides.html'; }
}

// ── API ───────────────────────────────────────────────
async function api(method, path, body) {
  try {
    const opts = { method, headers: { 'Content-Type': 'application/json' } };
    if (body) opts.body = JSON.stringify(body);
    const res  = await fetch(API + path, opts);
    const data = await res.json();
    return { ok: res.ok, data, status: res.status };
  } catch (e) {
    return { ok: false, data: { error: 'Network error. Is the server running?' }, status: 0 };
  }
}

// ── NAV ───────────────────────────────────────────────
async function buildNav(active, role) {
  const user = getUser();
  if (!user) return;

  let unread = 0;
  try {
    const r = await fetch(`${API}/notifications/unread/${user.user_id}`);
    const d = await r.json();
    unread = d.unread_count || 0;
  } catch(e) {}

  const driverLinks = [
    { href: 'rides.html',    label: 'My Rides',  icon: '🚗' },
    { href: 'bookings.html', label: 'Bookings',  icon: '📋' },
  ];
  const passengerLinks = [
    { href: 'home.html',     label: 'Find Rides', icon: '🔍' },
    { href: 'bookings.html', label: 'My Bookings',icon: '📋' },
    { href: 'ratings.html',  label: 'Rate Driver',icon: '⭐' },
  ];
  const links = role === 'driver' ? driverLinks : passengerLinks;
  const initials = user.name.split(' ').map(w => w[0]).join('').slice(0,2).toUpperCase();
  const notifHref = 'notifications.html';

  document.getElementById('nav').innerHTML = `
    <a class="nav-logo" href="${role === 'driver' ? 'rides.html' : 'home.html'}">
      <div class="wheel-icon">${WHEEL_SVG}</div>
      <span class="nav-brand">Share<span>Wheel</span></span>
    </a>
    ${links.map(l => `<a class="nav-link ${active===l.href?'active':''}" href="${l.href}">${l.icon} ${l.label}</a>`).join('')}
    <div class="nav-right">
      <a class="notif-btn" href="${notifHref}" title="Notifications">
        <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
          <path d="M18 8A6 6 0 006 8c0 7-3 9-3 9h18s-3-2-3-9"/><path d="M13.73 21a2 2 0 01-3.46 0"/>
        </svg>
        ${unread > 0 ? `<span class="notif-badge">${unread}</span>` : ''}
      </a>
      <div style="position:relative;">
        <div class="nav-avatar" id="avatarBtn" onclick="toggleProfileDropdown()">${initials}</div>
        <div class="profile-dropdown" id="profileDropdown">
          <div class="profile-header">
            <div class="name">${user.name}</div>
            <div class="email">${user.email}</div>
            <div class="role-chip">${role === 'driver' ? '🚗 Driver' : '🧑‍🎓 Passenger'}</div>
          </div>
          <div class="dropdown-item" onclick="openEditProfile()">✏️ Edit Profile</div>
          <div class="dropdown-divider"></div>
          <div class="dropdown-item danger" onclick="logout()">→ Sign Out</div>
        </div>
      </div>
      <span class="nav-username">${user.name.split(' ')[0].toUpperCase()}</span>
    </div>
  `;

  // Close dropdown when clicking outside
  document.addEventListener('click', function(e) {
    const btn = document.getElementById('avatarBtn');
    const dd  = document.getElementById('profileDropdown');
    if (btn && dd && !btn.contains(e.target) && !dd.contains(e.target)) {
      dd.classList.remove('open');
    }
  });
}

function toggleProfileDropdown() {
  document.getElementById('profileDropdown').classList.toggle('open');
}

// ── EDIT PROFILE MODAL ─────────────────────────────────
function openEditProfile() {
  document.getElementById('profileDropdown').classList.remove('open');
  const user = getUser();
  let modal = document.getElementById('editProfileModal');
  if (!modal) {
    modal = document.createElement('div');
    modal.id = 'editProfileModal';
    modal.className = 'edit-modal-overlay';
    modal.innerHTML = `
      <div class="edit-modal">
        <h3>Edit Profile</h3>
        <div class="field"><label>Full Name</label><input id="ep_name"/></div>
        <div class="field" style="margin-top:12px;"><label>Email</label><input type="email" id="ep_email"/></div>
        <div class="field" style="margin-top:12px;"><label>New Password <span style="font-weight:400;text-transform:none;letter-spacing:0;font-size:11px;">(leave blank to keep current)</span></label><input type="password" id="ep_pass" placeholder="••••••••"/></div>
        <div class="btn-row" style="margin-top:20px;">
          <button class="btn-ghost" onclick="closeEditProfile()">Cancel</button>
          <button class="btn-primary" onclick="saveProfile()">Save Changes</button>
        </div>
      </div>`;
    document.body.appendChild(modal);
    modal.addEventListener('click', e => { if (e.target === modal) closeEditProfile(); });
  }
  document.getElementById('ep_name').value  = user.name;
  document.getElementById('ep_email').value = user.email;
  document.getElementById('ep_pass').value  = '';
  modal.classList.add('open');
}

function closeEditProfile() {
  const m = document.getElementById('editProfileModal');
  if (m) m.classList.remove('open');
}

async function saveProfile() {
  const user  = getUser();
  const name  = document.getElementById('ep_name').value.trim();
  const email = document.getElementById('ep_email').value.trim();
  const pass  = document.getElementById('ep_pass').value;
  if (!name || !email) { toast('Name and email are required.', 'error'); return; }
  const { ok, data } = await api('PUT', `/users/${user.user_id}`, { name, email, password: pass });
  if (ok) {
    setUser({ ...user, name: data.name, email: data.email });
    toast('Profile updated successfully!', 'success');
    closeEditProfile();
    buildNav(null, user.role);
  } else {
    toast(data.error || 'Failed to update profile.', 'error');
  }
}

// ── BLOBS ─────────────────────────────────────────────
function addBlobs() {
  if (document.querySelector('.blob')) return;
  [1,2,3,4].forEach(i => {
    const b = document.createElement('div');
    b.className = `blob blob-${i}`;
    document.body.prepend(b);
  });
}
