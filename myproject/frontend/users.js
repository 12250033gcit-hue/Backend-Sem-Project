requireLogin();
buildNav('users.html');

async function createUser() {
  await apiCall('POST', '/users/add', {
    name:     document.getElementById('c_name').value.trim(),
    email:    document.getElementById('c_email').value.trim(),
    password: document.getElementById('c_password').value,
    role:     document.getElementById('c_role').value,
  }, 'createRes');
}

async function getUser_() {
  const id = document.getElementById('g_id').value;
  if (!id) return showResponse('getRes', { error: 'Please enter a User ID' }, true);
  await apiCall('GET', `/users/${id}`, null, 'getRes');
}

async function updateUser() {
  const id = document.getElementById('u_id').value;
  if (!id) return showResponse('updateRes', { error: 'Please enter a User ID' }, true);
  await apiCall('PUT', `/users/${id}`, {
    name:  document.getElementById('u_name').value.trim(),
    email: document.getElementById('u_email').value.trim(),
    role:  document.getElementById('u_role').value,
  }, 'updateRes');
}

async function deleteUser() {
  const id = document.getElementById('d_id').value;
  if (!id) return showResponse('deleteRes', { error: 'Please enter a User ID' }, true);
  await apiCall('DELETE', `/users/${id}`, null, 'deleteRes');
}

async function listUsers() {
  const { ok, data } = await apiCall('GET', '/users', null, 'listRes');
}
