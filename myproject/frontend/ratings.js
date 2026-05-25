requireLogin();
buildNav('ratings.html');

function setupStars(pickerId, hiddenId) {
  const container = document.getElementById(pickerId);
  const hidden    = document.getElementById(hiddenId);
  container.querySelectorAll('span').forEach(star => {
    star.addEventListener('click', () => {
      const val = parseInt(star.dataset.v);
      hidden.value = val;
      container.querySelectorAll('span').forEach(s => {
        s.classList.toggle('active', parseInt(s.dataset.v) <= val);
      });
    });
  });
}

setupStars('starPicker',  'c_rating');
setupStars('starPickerU', 'u_rating');

async function createRating() {
  const rating = parseInt(document.getElementById('c_rating').value);
  if (!rating) return showResponse('createRes', { error: 'Please select a star rating' }, true);
  // FIX: reviewer_id and reviewee_id must be strings (user IDs are strings in the backend)
  const reviewer_id = document.getElementById('c_reviewer_id').value.trim();
  const reviewee_id = document.getElementById('c_reviewee_id').value.trim();
  const ride_id     = parseInt(document.getElementById('c_ride_id').value) || 0;
  if (!reviewer_id) return showResponse('createRes', { error: 'Please enter a Reviewer ID' }, true);
  if (!reviewee_id) return showResponse('createRes', { error: 'Please enter a Reviewee ID' }, true);
  if (!ride_id)     return showResponse('createRes', { error: 'Please enter a valid Ride ID' }, true);
  await apiCall('POST', '/ratings/add', {
    ride_id,
    reviewer_id,
    reviewee_id,
    rating,
    comment: document.getElementById('c_comment').value.trim(),
  }, 'createRes');
}

async function getRating() {
  const id = document.getElementById('g_id').value;
  if (!id) return showResponse('getRes', { error: 'Please enter a Rating ID' }, true);
  await apiCall('GET', `/ratings/${id}`, null, 'getRes');
}

async function updateRating() {
  const id = document.getElementById('u_id').value;
  if (!id) return showResponse('updateRes', { error: 'Please enter a Rating ID' }, true);
  const rating = parseInt(document.getElementById('u_rating').value);
  if (!rating) return showResponse('updateRes', { error: 'Please select a star rating' }, true);
  // FIX: reviewer_id and reviewee_id must be strings
  const reviewer_id = document.getElementById('u_reviewer_id').value.trim();
  const reviewee_id = document.getElementById('u_reviewee_id').value.trim();
  await apiCall('PUT', `/ratings/${id}`, {
    ride_id:  parseInt(document.getElementById('u_ride_id').value) || 0,
    reviewer_id,
    reviewee_id,
    rating,
    comment: document.getElementById('u_comment').value.trim(),
  }, 'updateRes');
}

async function deleteRating() {
  const id = document.getElementById('d_id').value;
  if (!id) return showResponse('deleteRes', { error: 'Please enter a Rating ID' }, true);
  await apiCall('DELETE', `/ratings/${id}`, null, 'deleteRes');
}

async function listRatings() {
  await apiCall('GET', '/ratings', null, 'listRes');
}
