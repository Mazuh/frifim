(() => {
  const preferences = document.querySelector('.public-preferences');
  if (preferences && typeof preferences.requestSubmit === 'function') {
    preferences.addEventListener('change', (event) => {
      if (event.target instanceof HTMLSelectElement) preferences.requestSubmit();
    });
    preferences.querySelector('button[type="submit"]').hidden = true;
  }

  const form = document.getElementById('signup-form');
  if (!form) return;
  const date = document.getElementById('birth-date');
  const unavailable = document.getElementById('signup-unavailable');
  const submit = form.querySelector('button[type="submit"]');
  submit.disabled = false;
  form.addEventListener('submit', (event) => {
    const [year, month, day] = date.value.split('-').map(Number);
    const today = new Date();
    const birthdayPending = today.getMonth() + 1 < month || (today.getMonth() + 1 === month && today.getDate() < day);
    const valid = date.validity.valid && today.getFullYear() - year - Number(birthdayPending) >= 18;
    date.value = '';
    if (!valid) {
      event.preventDefault();
      const card = form.closest('.auth-card');
      card.replaceChildren(unavailable.content);
      card.querySelector('h2').focus();
    }
  });
})();
