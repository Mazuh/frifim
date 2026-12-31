(() => {
  const locale = window.frifimLocale;
  const requestedSection = location.hash.slice(1).split('/')[0];
  // Preserve the links used for earlier mockup iterations.
  if (['home', 'finance', 'shopping'].includes(requestedSection)) {
    location.replace(`app.html${location.hash}`);
    return;
  }
  const themeKey = 'frifim-prototype-theme';
  const mediaTheme = window.matchMedia('(prefers-color-scheme: dark)');
  const themeSelect = document.getElementById('public-theme');
  let themeChoice = 'system';
  try { themeChoice = localStorage.getItem(themeKey) || 'system'; } catch { /* Optional storage. */ }
  if (!['system', 'light', 'dark'].includes(themeChoice)) themeChoice = 'system';
  function applyTheme() {
    const theme = themeChoice === 'system' ? (mediaTheme.matches ? 'dark' : 'light') : themeChoice;
    document.documentElement.dataset.theme = theme;
    document.querySelector('.auth-logo').src = `assets/logo-${theme}.svg`;
    themeSelect.value = themeChoice;
  }
  themeSelect.addEventListener('change', () => {
    themeChoice = themeSelect.value;
    try { localStorage.setItem(themeKey, themeChoice); } catch { /* Optional storage. */ }
    applyTheme();
  });
  mediaTheme.addEventListener('change', applyTheme);
  const languageSelects = [document.getElementById('public-language'), document.getElementById('signup-language')];
  function updateLanguageSelectors() {
    for (const select of languageSelects) {
      select.innerHTML = locale.languageOptions.map(([value, name]) => `<option value="${value}">${name}</option>`).join('');
      select.value = locale.getPreference();
    }
  }
  function applyLanguage() {
    updateLanguageSelectors();
    locale.translate();
    document.title = `Frifim — ${locale.t('A vida em casa, em ordem.')}`;
  }
  languageSelects.forEach((select) => select.addEventListener('change', () => {
    const household = document.querySelector('#household-form [name=household]');
    const wasDefault = household.value === household.defaultValue;
    locale.setPreference(select.value);
    if (wasDefault) household.value = household.defaultValue = locale.t('Nossa casa');
    applyLanguage();
  }));
  const params = new URLSearchParams(location.search);
  const invite = params.get('invite');
  const inviteInput = document.querySelector('#signup-form [name=invite]');
  if (invite) inviteInput.value = invite;
  if (invite && !location.hash) history.replaceState(null, '', '#signup');
  document.querySelector('#household-form [name=household]').defaultValue = locale.t('Nossa casa');
  function showScreen() {
    const hash = location.hash.slice(1);
    const screen = ['signup', 'onboarding', 'join'].includes(hash) ? hash : 'login';
    document.querySelectorAll('[data-auth-screen]').forEach((section) => { section.hidden = section.dataset.authScreen !== screen; });
    window.scrollTo({ top: 0, behavior: 'instant' });
  }
  window.addEventListener('hashchange', showScreen);
  function enterApp() {
    // Neither credentials nor invitation contents are sent or stored.
    location.assign('app.html#home');
  }
  document.getElementById('login-form').addEventListener('submit', (event) => {
    event.preventDefault();
    enterApp();
  });
  document.getElementById('signup-form').addEventListener('submit', (event) => {
    event.preventDefault();
    location.hash = inviteInput.value.trim() ? 'join' : 'onboarding';
    // Clear prototype password inputs when leaving account creation.
    for (const password of event.target.querySelectorAll('input[type=password]')) password.value = '';
  });
  document.getElementById('household-form').addEventListener('submit', (event) => {
    event.preventDefault();
    enterApp();
  });
  document.getElementById('join-button').addEventListener('click', enterApp);
  document.querySelectorAll('.auth-form button[type=submit]').forEach((button) => { button.disabled = false; });
  applyTheme();
  applyLanguage();
  showScreen();
})();
