requireLogin();
buildNav('bookings.html');

async function createBooking() {
  await apiCall('POST', '/bookings/add', {
    ride_id:      parseInt(document.getElementById('c_ride_id').value) || 0,
    passenger_id: parseInt(document.getElementById('c_passenger_id').value) || 0,
    seats_booked: parseInt(document.getElementById('c_seats_booked').value) || 0,
    status:       document.getElementById('c_status').value,
  }, 'createRes');
}

async function getBooking() {
  const id = document.getElementById('g_id').value;
  if (!id) return showResponse('getRes', { error: 'Please enter a Booking ID' }, true);
  await apiCall('GET', `/bookings/${id}`, null, 'getRes');
}

async function updateBooking() {
  const id = document.getElementById('u_id').value;
  if (!id) return showResponse('updateRes', { error: 'Please enter a Booking ID' }, true);
  await apiCall('PUT', `/bookings/${id}`, {
    seats_booked: parseInt(document.getElementById('u_seats_booked').value) || 0,
    status:       document.getElementById('u_status').value,
  }, 'updateRes');
}

async function deleteBooking() {
  const id = document.getElementById('d_id').value;
  if (!id) return showResponse('deleteRes', { error: 'Please enter a Booking ID' }, true);
  await apiCall('DELETE', `/bookings/${id}`, null, 'deleteRes');
}

async function listBookings() {
  await apiCall('GET', '/bookings', null, 'listRes');
}
