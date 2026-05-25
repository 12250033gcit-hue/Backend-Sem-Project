requireLogin();
buildNav('rides.html');

async function createRide() {
  await apiCall('POST', '/rides/add', {
    driver_id:       parseInt(document.getElementById('c_driver_id').value) || 0,
    pickup:          document.getElementById('c_pickup').value.trim(),
    destination:     document.getElementById('c_destination').value.trim(),
    time:            document.getElementById('c_time').value.trim(),
    seats_available: parseInt(document.getElementById('c_seats').value) || 1,
    status:          document.getElementById('c_status').value,
  }, 'createRes');
}

async function getRide() {
  const id = document.getElementById('g_id').value;
  if (!id) return showResponse('getRes', { error: 'Please enter a Ride ID' }, true);
  await apiCall('GET', `/rides/${id}`, null, 'getRes');
}

async function updateRide() {
  const id = document.getElementById('u_id').value;
  if (!id) return showResponse('updateRes', { error: 'Please enter a Ride ID' }, true);
  await apiCall('PUT', `/rides/${id}`, {
    pickup:          document.getElementById('u_pickup').value.trim(),
    destination:     document.getElementById('u_destination').value.trim(),
    time:            document.getElementById('u_time').value.trim(),
    seats_available: parseInt(document.getElementById('u_seats').value) || 1,
    status:          document.getElementById('u_status').value,
  }, 'updateRes');
}

async function deleteRide() {
  const id = document.getElementById('d_id').value;
  if (!id) return showResponse('deleteRes', { error: 'Please enter a Ride ID' }, true);
  await apiCall('DELETE', `/rides/${id}`, null, 'deleteRes');
}

async function listRides() {
  await apiCall('GET', '/rides', null, 'listRes');
}
