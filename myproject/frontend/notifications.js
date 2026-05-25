requireLogin();
buildNav('notifications.html');

async function createNotif() {
  await apiCall('POST', '/notifications/add', {
    user_id: parseInt(document.getElementById('c_user_id').value) || 0,
    message: document.getElementById('c_message').value.trim(),
    is_read: document.getElementById('c_is_read').value === 'true',
  }, 'createRes');
}

async function getNotif() {
  const id = document.getElementById('g_id').value;
  if (!id) return showResponse('getRes', { error: 'Please enter a Notification ID' }, true);
  await apiCall('GET', `/notifications/${id}`, null, 'getRes');
}

async function updateNotif() {
  const id = document.getElementById('u_id').value;
  if (!id) return showResponse('updateRes', { error: 'Please enter a Notification ID' }, true);
  await apiCall('PUT', `/notifications/${id}`, {
    message: document.getElementById('u_message').value.trim(),
    is_read: document.getElementById('u_is_read').value === 'true',
  }, 'updateRes');
}

async function deleteNotif() {
  const id = document.getElementById('d_id').value;
  if (!id) return showResponse('deleteRes', { error: 'Please enter a Notification ID' }, true);
  await apiCall('DELETE', `/notifications/${id}`, null, 'deleteRes');
}

async function listNotifs() {
  await apiCall('GET', '/notifications', null, 'listRes');
}
