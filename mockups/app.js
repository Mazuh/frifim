// Display-only sample data for the interface prototype. Nothing is sent to a server.
const locale = window.frifimLocale;
const icon = (name, size = '') => `<svg class="icon ${size}" aria-hidden="true"><use href="#i-${name}"/></svg>`;
const money = (amount, currency = 'EUR') => new Intl.NumberFormat(locale.getCode(), { style: 'currency', currency }).format(amount);
const rates = { EUR: 1, USD: 0.92, BRL: 0.16, GBP: 1.16, CAD: 0.67, JPY: 0.0061, CHF: 1.04, AUD: 0.60, MXN: 0.05 };
const toCurrency = (amount, from, to = 'EUR') => amount * rates[from] / rates[to];
const availableCurrencies = Intl.supportedValuesOf ? Intl.supportedValuesOf('currency') : Object.keys(rates);
const currencyCodes = [...new Set(['EUR', 'USD', 'BRL', ...availableCurrencies])];
const selected = (value, wanted) => value === wanted ? 'selected' : '';
const option = (value, name, wanted) => `<option value="${value}" ${selected(value, wanted)}>${name}</option>`;
function localizedCurrencyChoices() {
  const names = new Intl.DisplayNames([locale.getCode()], { type: 'currency' });
  return currencyCodes.map((code) => [code, `${code} · ${names.of(code)}`]);
}
let currencyChoices = localizedCurrencyChoices();
const currencySelect = (value = 'EUR') => currencyChoices.map(([code, label]) => option(code, label, value)).join('');
const escapeHTML = (text = '') => String(text).replace(/[&<>"']/g, (char) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' })[char]);

const mainBudget = [
  { id: 'income', name: 'Renda do trabalho', type: 'income', value: 6500, currency: 'USD', source: 'usd', status: 'Recebido', nextMonth: true, note: 'Receita em dólar. Pode variar com a carga horária. Recebimento no começo do mês.' },
  { id: 'rent', name: 'Aluguel', type: 'expense', value: 1050, currency: 'EUR', source: 'santander-debit', status: 'Automático', nextMonth: true, essential: true, note: 'Valor fixo. Débito automático no dia 2.' },
  { id: 'tax', name: 'Imposto sobre renda', type: 'expense', value: 1170, currency: 'USD', source: 'santander-debit', status: 'Pendente', nextMonth: true, essential: true, percent: 18, note: '18% da renda do trabalho. Conferir a guia de pagamento antes do fim do mês.' },
  { id: 'social', name: 'Contribuição social', type: 'expense', value: 350, currency: 'EUR', source: 'santander-debit', status: 'Automático', nextMonth: true, essential: true, note: 'Cobrança automática no fim do mês.' },
  { id: 'health', name: 'Plano de saúde', type: 'expense', value: 480, currency: 'BRL', source: 'inter-debit', status: 'Pendente', nextMonth: true, essential: true, note: 'Conferir a cobrança no aplicativo da operadora. Vencimento dia 31.' },
  { id: 'power', name: 'Energia elétrica', type: 'expense', value: 92, currency: 'EUR', source: 'santander-debit', status: 'Automático', nextMonth: true, essential: true, note: 'Valor estimado. Costuma variar com a estação.' },
  { id: 'groceries', name: 'Supermercado', type: 'expense', value: 450, currency: 'EUR', source: 'santander-credit', status: 'Ciente', nextMonth: true, essential: true, note: 'Teto mensal para compras de alimentação e higiene.' },
  { id: 'fun', name: 'Entretenimento', type: 'expense', value: 280, currency: 'EUR', source: 'santander-credit', status: 'Ciente', nextMonth: true, note: 'Estimativa para passeios e restaurantes.' },
  { id: 'stream', name: 'Streaming', type: 'expense', value: 14.99, currency: 'EUR', source: 'santander-credit', status: 'Automático', nextMonth: true },
  { id: 'phone', name: 'Celular no Brasil', type: 'expense', value: 55, currency: 'BRL', source: 'inter-credit', status: 'Automático', nextMonth: true, essential: true },
  { id: 'moving', name: 'Transporte da mudança', type: 'expense', value: 150, currency: 'EUR', source: 'paypal', status: 'Pago', nextMonth: false, note: 'Último pagamento da mudança.' },
];
const mainSources = [
  { id: 'usd', name: 'Conta USD', kind: 'direct' },
  { id: 'santander-debit', name: 'Santander débito', kind: 'direct' },
  { id: 'inter-debit', name: 'Inter débito', kind: 'direct' },
  { id: 'santander-credit', name: 'Santander crédito', kind: 'credit' },
  { id: 'inter-credit', name: 'Inter crédito', kind: 'credit' },
  { id: 'paypal', name: 'PayPal', kind: 'direct' },
];
const parentsBudget = [
  { id: 'parents-income', name: 'Renda familiar', type: 'income', value: 8000, currency: 'BRL', source: 'parents-debit', status: 'Recebido', nextMonth: true },
  { id: 'parents-home', name: 'Condomínio', type: 'expense', value: 650, currency: 'BRL', source: 'parents-debit', status: 'Pago', nextMonth: true, essential: true, note: 'Boleto mensal, dia 10.' },
  { id: 'parents-power', name: 'Energia elétrica', type: 'expense', value: 260, currency: 'BRL', source: 'parents-debit', status: 'Pendente', nextMonth: true, essential: true },
  { id: 'parents-food', name: 'Supermercado', type: 'expense', value: 1200, currency: 'BRL', source: 'parents-credit', status: 'Ciente', nextMonth: true, essential: true },
];
function makeMonths(items, previousOverrides = {}) {
  return [
    { label: 'Novembro de 2026', tag: 'Histórico', items: items.map((item) => ({ ...item, ...previousOverrides[item.id] })) },
    { label: 'Dezembro de 2026', tag: 'Mês atual', items: items.map((item) => ({ ...item })) },
    { label: 'Janeiro de 2027', tag: 'Planejado', items: items.filter((item) => item.nextMonth).map((item) => ({ ...item, status: item.status === 'Automático' ? 'Automático' : 'Pendente' })) },
  ];
}
const receiptStatuses = [
  { name: 'Recebido', color: 'success', meaning: 'A receita foi recebida conforme o orçamento.' },
  { name: 'Recebido a menos', color: 'warning', meaning: 'O valor recebido foi menor que o previsto.' },
  { name: 'Recebido a mais', color: 'success', meaning: 'O valor recebido foi maior que o previsto.' },
];
const expenseStatuses = [
  { name: 'Pago', color: 'success', meaning: 'A despesa foi paga conforme o orçamento.' },
  { name: 'Pago a menos', color: 'success', meaning: 'O valor pago foi menor que o previsto.' },
  { name: 'Pago a mais', color: 'warning', meaning: 'O valor pago foi maior que o previsto.' },
];
const commonStatuses = [
  { name: 'Pendente', color: 'warning', meaning: 'Ainda requer atenção ou confirmação.' },
  { name: 'Automático', color: 'info', meaning: 'A movimentação está prevista para acontecer automaticamente.' },
  { name: 'Ciente', color: 'neutral', meaning: 'O orçamento foi considerado. Não exige confirmação individual.' },
  { name: 'Não ocorreu', color: 'neutral', meaning: 'A movimentação prevista não aconteceu ou foi dispensada neste mês.' },
];
const statusStyles = Object.fromEntries([...receiptStatuses, ...expenseStatuses, ...commonStatuses].map((status) => [status.name, status.color]));
const statusPill = (status) => `<span class="pill ${statusStyles[status] || 'neutral'}">${status}</span>`;
const statusOptions = (type) => [commonStatuses[0], ...(type === 'income' ? receiptStatuses : expenseStatuses), ...commonStatuses.slice(1)].map((status) => status.name);
const statusChoices = (type) => statusOptions(type).map((name) => [name, name]);

const mainShoppingLists = [
  { id: 'weekly', name: 'Compras semanais', currency: 'EUR', icon: 'basket', sections: [
    { name: 'Hortifruti', icon: 'leaf', items: [
      { id: 'tomatoes', name: 'Tomate', quantity: '500 g', status: 'pending', price: 2.25 },
      { id: 'bananas', name: 'Banana', quantity: '1 cacho', status: 'pending' },
      { id: 'apples', name: 'Maçã', quantity: '1 kg', status: 'bought', price: 2.49 },
      { id: 'lettuce', name: 'Alface', quantity: '1 un.', status: 'skipped', note: 'Já temos em casa' },
    ] },
    { name: 'Carnes, frios e laticínios', icon: 'basket', items: [
      { id: 'chicken', name: 'Peito de frango', quantity: '1 kg', status: 'pending' },
      { id: 'yogurt', name: 'Iogurte natural', quantity: '6 un.', status: 'pending', photo: true, note: 'Sem açúcar, pote azul' },
      { id: 'milk', name: 'Leite integral', quantity: '2 L', status: 'bought', price: 2.30 },
    ] },
    { name: 'Higiene e limpeza', icon: 'bottle', items: [
      { id: 'soap', name: 'Sabonete líquido', quantity: '1 un.', status: 'pending' },
      { id: 'toothpaste', name: 'Pasta de dentes', quantity: '2 un.', status: 'missing', note: 'Marca indisponível' },
    ] },
  ] },
  { id: 'monthly', name: 'Compras mensais', currency: 'EUR', icon: 'basket', sections: [
    { name: 'Despensa', icon: 'coffee', items: [
      { id: 'rice', name: 'Arroz', quantity: '2 kg', status: 'pending', price: 4.60 },
      { id: 'olive', name: 'Azeite extra virgem', quantity: '750 ml', status: 'pending', price: 8.90, photo: true, note: 'Garrafa de vidro' },
      { id: 'coffee', name: 'Café', quantity: '1 pacote', status: 'bought', price: 5.40 },
      { id: 'pasta', name: 'Massa', quantity: '3 pacotes', status: 'skipped', note: 'Ainda tem' },
    ] },
    { name: 'Limpeza', icon: 'bottle', items: [
      { id: 'detergent', name: 'Detergente', quantity: '2 un.', status: 'pending' },
      { id: 'paper', name: 'Papel higiênico', quantity: '12 rolos', status: 'pending' },
      { id: 'laundry', name: 'Sabão para roupas', quantity: '1 un.', status: 'bought', price: 6.95 },
    ] },
  ] },
  { id: 'pharmacy', name: 'Farmácia', currency: 'BRL', icon: 'shield', sections: [
    { name: 'Cuidados', icon: 'shield', items: [
      { id: 'sunscreen', name: 'Protetor solar', quantity: '1 un.', status: 'pending', price: 65 },
      { id: 'vitamins', name: 'Vitaminas', quantity: '1 caixa', status: 'pending' },
      { id: 'bandages', name: 'Curativos', quantity: '1 caixa', status: 'bought' },
    ] },
  ] },
];
const families = [
  { id: 'home', name: 'Nossa casa', members: ['Marina', 'Alex'], defaultCurrency: 'EUR', sources: mainSources, lists: mainShoppingLists, months: makeMonths(mainBudget, { income: { value: 6300, status: 'Recebido a menos' }, tax: { value: 1134, status: 'Pago' }, health: { status: 'Pago a menos' }, power: { value: 140, status: 'Pago a mais' }, fun: { value: 380 } }) },
  { id: 'parents', name: 'Casa dos pais', members: ['Marina', 'Paulo'], defaultCurrency: 'BRL', sources: [{ id: 'parents-debit', name: 'Banco débito', kind: 'direct' }, { id: 'parents-credit', name: 'Banco crédito', kind: 'credit' }], months: makeMonths(parentsBudget), lists: [{ id: 'parents-weekly', name: 'Feira', currency: 'BRL', icon: 'basket', sections: [{ name: 'Hortifruti', icon: 'leaf', items: [{ id: 'parents-fruit', name: 'Frutas', quantity: '1 kg', status: 'pending' }, { id: 'parents-vegetables', name: 'Verduras', quantity: '2 un.', status: 'bought' }] }] }] },
];
let currentFamily = families[0];
try {
  for (const family of families) {
    const savedCurrency = localStorage.getItem(`frifim-prototype-currency-${family.id}`);
    if (currencyCodes.includes(savedCurrency)) family.defaultCurrency = savedCurrency;
  }
  currentFamily = families.find((family) => family.id === localStorage.getItem('frifim-prototype-family')) || families[0];
} catch { /* The prototype works without storage. */ }
let sampleMonths = currentFamily.months;
let shoppingLists = currentFamily.lists;
let activeListId = shoppingLists[0].id;
let monthIndex = 1;
let sourceFilter = '';
let displayCurrency = currentFamily.defaultCurrency;
const paymentSource = (id) => currentFamily.sources.find((source) => source.id === id);
const itemStatus = { pending: 'Pendente', bought: 'Comprado', skipped: 'Dispensado', missing: 'Não encontrado' };
const itemStatusIcons = { pending: '', bought: 'check', skipped: 'minus', missing: 'x' };
const activeList = () => shoppingLists.find((list) => list.id === activeListId);
const allItems = (list) => list.sections.flatMap((section) => section.items);
const listProgress = (list) => {
  const items = allItems(list);
  const resolved = items.filter((item) => item.status !== 'pending').length;
  return { total: items.length, resolved, pending: items.length - resolved, percent: items.length ? Math.round(100 * resolved / items.length) : 0 };
};

function renderShopping() {
  const list = activeList();
  const progress = listProgress(list);
  document.getElementById('home-lists').innerHTML = shoppingLists.map((entry) => {
    const count = listProgress(entry);
    return `<a class="home-list" href="#shopping/${entry.id}"><div><strong>${entry.name}</strong><small>${count.pending} ${count.pending === 1 ? 'item a comprar' : 'itens a comprar'}</small><div class="mini-bar"><span style="width:${count.percent}%"></span></div></div>${icon('right', 'small')}</a>`;
  }).join('');
  document.getElementById('shopping-lists').innerHTML = shoppingLists.map((entry) => {
    const count = listProgress(entry);
    return `<a class="list-card ${entry.id === list.id ? 'active' : ''}" href="#shopping/${entry.id}" ${entry.id === list.id ? 'aria-current="page"' : ''}><span class="section-icon">${icon(entry.icon)}</span><div><strong>${entry.name}</strong><small>${count.pending} a comprar · ${entry.currency}</small></div><div class="mini-bar"><span style="width:${count.percent}%"></span></div></a>`;
  }).join('');
  document.getElementById('list-name').textContent = list.name;
  document.getElementById('list-currency').textContent = list.currency;
  document.getElementById('shopping-count').textContent = `${progress.resolved} de ${progress.total} itens resolvidos`;
  document.getElementById('shopping-progress').innerHTML = `<div class="mini-bar" role="progressbar" aria-label="Itens resolvidos" aria-valuenow="${progress.percent}" aria-valuemin="0" aria-valuemax="100"><span style="width:${progress.percent}%"></span></div>`;
  document.getElementById('shopping-sections').innerHTML = list.sections.map((section) => {
    const sortedItems = [...section.items].sort((a, b) => Number(a.status !== 'pending') - Number(b.status !== 'pending'));
    const remaining = section.items.filter((item) => item.status === 'pending').length;
    return `<section class="shopping-section"><div class="shopping-section-header"><h3>${icon(section.icon)} ${section.name}</h3><span>${remaining} a comprar</span></div>${sortedItems.map((item) => {
      const status = item.status;
      const details = [item.quantity, status === 'pending' || status === 'bought' ? item.note : `${itemStatus[status]}${item.note ? ` · ${item.note}` : ''}`].filter(Boolean).join(' · ');
      return `<div class="shopping-row ${status === 'pending' ? '' : 'resolved'}"><button type="button" class="check-control ${status}" data-check-item="${item.id}" aria-label="${escapeHTML(item.name)}: ${itemStatus[status]}. ${status === 'pending' ? 'Marcar comprado' : 'Reabrir'}">${itemStatusIcons[status] ? icon(itemStatusIcons[status]) : ''}</button><div class="shop-item-name"><strong>${escapeHTML(item.name)}</strong><small>${escapeHTML(details)}</small></div>${item.photo ? `<button class="product-photo" data-photo-item="${item.id}" title="Foto de referência" aria-label="Foto de referência de ${escapeHTML(item.name)}">${icon('image', 'small')}</button>` : ''}${item.price != null ? `<span class="shopping-price">${money(item.price, list.currency)}</span>` : ''}<button class="icon-button" data-item-status="${item.id}" aria-label="Opções de ${escapeHTML(item.name)}">${icon('more')}</button></div>`;
    }).join('')}</section>`;
  }).join('');
  const priced = allItems(list).filter((item) => item.price != null);
  document.getElementById('shopping-total').innerHTML = `<span>Preços informados · ${priced.length} de ${progress.total} itens</span><strong>${money(priced.reduce((sum, item) => sum + item.price, 0), list.currency)}</strong>`;
  locale.translate();
}

function totals(items, currency = displayCurrency) {
  const sums = { income: 0, expense: 0 };
  for (const item of items) sums[item.type] += toCurrency(item.value, item.currency, currency);
  return { ...sums, remaining: sums.income - sums.expense };
}
function renderFamily() {
  document.getElementById('current-family-name').textContent = currentFamily.name;
  document.getElementById('sidebar-family-name').textContent = currentFamily.name;
  document.getElementById('sidebar-member-count').textContent = `${currentFamily.members.length} membros`;
  document.getElementById('family-menu').innerHTML = `${families.map((family) => `<button data-switch-family="${family.id}">${icon('home', 'small')}<span>${family.name}</span>${family.id === currentFamily.id ? `<span class="push-right">${icon('check', 'small')}</span>` : ''}</button>`).join('')}<div class="popup-divider"></div><button data-dialog="manage-families">${icon('settings', 'small')} Gerenciar famílias</button><button data-dialog="new-family">${icon('plus', 'small')} Nova família</button>`;
  const avatars = currentFamily.members.map((name, index) => `<span class="avatar ${index ? 'second-avatar' : ''}" title="${name}">${name[0]}</span>`).join('');
  document.getElementById('home-family-avatars').innerHTML = avatars;
  document.getElementById('shopping-family-avatars').innerHTML = avatars;
  locale.translate();
}
function renderHome() {
  const current = sampleMonths[1];
  const amounts = totals(current.items, currentFamily.defaultCurrency);
  const format = (amount) => Number.isFinite(amount) ? money(amount, currentFamily.defaultCurrency) : '—';
  document.getElementById('home-remaining').textContent = format(amounts.remaining);
  document.getElementById('home-expense').textContent = format(amounts.expense);
  document.getElementById('home-free').textContent = format(amounts.remaining);
  document.getElementById('home-income').textContent = format(amounts.income);
  const share = Number.isFinite(amounts.income) && amounts.income > 0 ? Math.min(100, 100 * amounts.expense / amounts.income) : 0;
  document.getElementById('home-budget-bar').innerHTML = `<span class="bar-spend" style="width:${share}%"></span><span class="bar-free" style="width:${100 - share}%"></span>`;
  const pending = current.items.filter((item) => item.status === 'Pendente');
  document.getElementById('home-pending-count').textContent = `${pending.length} ${pending.length === 1 ? 'item' : 'itens'} em dezembro`;
  document.getElementById('home-pending-rows').innerHTML = pending.map((item) => `<div class="attention-row"><div class="section-icon warning-icon">${icon('clock')}</div><div class="row-name"><strong>${item.name}</strong><span>${paymentSource(item.source)?.name || 'Sem fonte'}</span></div><div class="row-end"><strong>${money(item.value, item.currency)}</strong>${statusPill(item.status)}</div></div>`).join('');
  locale.translate();
}
function switchFamily(id) {
  const family = families.find((entry) => entry.id === id);
  if (!family) return;
  currentFamily = family;
  sampleMonths = family.months;
  shoppingLists = family.lists;
  activeListId = shoppingLists[0].id;
  monthIndex = 1;
  sourceFilter = '';
  displayCurrency = family.defaultCurrency;
  try { localStorage.setItem('frifim-prototype-family', family.id); } catch { /* No storage required. */ }
  document.querySelectorAll('details[open]').forEach((details) => { details.open = false; });
  if (modal.open) modal.close();
  renderFamily();
  renderHome();
  renderShopping();
  renderBudget();
  if (location.hash.startsWith('#shopping/')) location.hash = '#shopping';
}
function renderBudget() {
  const month = sampleMonths[monthIndex];
  const amounts = totals(month.items);
  document.getElementById('month-label').textContent = month.label;
  document.getElementById('month-tag').textContent = month.tag;
  document.getElementById('previous-month').disabled = monthIndex === 0;
  document.getElementById('next-month').disabled = monthIndex === sampleMonths.length - 1;
  document.getElementById('current-month').hidden = monthIndex === 1;
  document.getElementById('display-currency-picker').innerHTML = searchPicker('displayCurrency', currencyChoices, displayCurrency, 'Moeda dos totais', true);
  const hasRate = Number.isFinite(amounts.remaining);
  document.getElementById('currency-hint').textContent = hasRate ? 'Câmbio ilustrativo · Apenas os totais são convertidos.' : 'Cotação indisponível neste protótipo. Os itens mantêm seus valores originais.';
  const metrics = [
    ['Receitas', amounts.income, 'down-left', 'income'],
    ['Despesas', amounts.expense, 'up-right', 'expense'],
    ['Sobra', amounts.remaining, 'wallet', 'remaining'],
  ];
  document.getElementById('finance-metrics').innerHTML = metrics.map(([label, amount, glyph, kind]) => `<div class="summary-metric ${kind}"><span class="metric-label"><span class="metric-glyph">${icon(glyph, 'small')}</span>${label}</span><strong>${hasRate ? money(amount, displayCurrency) : '—'}</strong></div>`).join('');
  const rows = month.items.filter((item) => !sourceFilter || item.source === sourceFilter);
  const sourceStrip = document.getElementById('source-filter-strip');
  sourceStrip.hidden = !sourceFilter;
  sourceStrip.innerHTML = sourceFilter ? `<span>${icon('card', 'small')} ${paymentSource(sourceFilter)?.name}</span><button class="text-button" data-action="clear-source">Ver todos ${icon('x', 'tiny')}</button>` : '';
  document.getElementById('budget-rows').innerHTML = rows.length ? rows.map((item) => {
    const source = paymentSource(item.source);
    const sign = item.type === 'income' ? '+' : '−';
    return `<div class="budget-grid budget-row"><div class="budget-name"><button class="budget-item-title" data-edit-budget="${item.id}" aria-label="Editar ${item.name}">${item.name}</button><span class="item-indicators">${item.essential ? `<button class="essential-mark" title="Essencial" aria-label="Essencial: ${item.name}" data-budget-essential="${item.id}">${icon('shield', 'small')}</button>` : ''}${item.note ? `<button class="note-button" title="Observações" aria-label="Observações de ${item.name}" data-budget-note="${item.id}">${icon('note', 'small')}</button>` : ''}</span></div><div class="amount-stack"><strong class="${item.type === 'income' ? 'income-amount' : ''}">${sign} ${money(item.value, item.currency)}</strong></div><div class="payment-cell ${source?.kind === 'credit' ? 'credit-source' : ''}">${source?.kind === 'credit' ? icon('card', 'tiny') : ''}<span>${source?.name || '—'}</span></div><div class="next-month-cell"><input type="checkbox" class="next-checkbox" data-next-month="${item.id}" aria-label="Incluir ${item.name} no próximo mês" ${item.nextMonth ? 'checked' : ''} ${monthIndex === 1 ? '' : 'disabled title="Disponível no mês atual"'}></div><div class="status-cell"><select class="status-select ${statusStyles[item.status]}" data-budget-status="${item.id}" aria-label="Situação de ${item.name}">${statusOptions(item.type).map((state) => option(state, state, item.status)).join('')}</select></div></div>`;
  }).join('') : '<div class="dialog-body"><p>Nenhum item nessa seleção.</p></div>';
  locale.translate();
}

// A hash selects a static screen. It also makes navigation and browser Back work.
function showPage() {
  const [pageName = 'home', detail] = location.hash.slice(1).split('/');
  const page = ['home', 'finance', 'shopping'].includes(pageName) ? pageName : 'home';
  document.querySelectorAll('[data-page]').forEach((element) => { element.hidden = element.dataset.page !== page; });
  document.querySelectorAll('[data-nav]').forEach((link) => {
    const active = link.dataset.nav === page;
    link.classList.toggle('active', active);
    if (active) link.setAttribute('aria-current', 'page'); else link.removeAttribute('aria-current');
  });
  document.getElementById('top-page').textContent = { home: 'Início', finance: 'Finanças', shopping: 'Compras' }[page];
  document.title = `Frifim — ${locale.t(document.getElementById('top-page').textContent)}`;
  if (page === 'shopping') {
    if (shoppingLists.some((list) => list.id === detail)) activeListId = detail;
    renderShopping();
  }
  if (page === 'finance') renderBudget();
  if (page === 'home') renderHome();
  locale.translate();
  window.scrollTo({ top: 0, behavior: 'instant' });
}
window.addEventListener('hashchange', showPage);

const mediaTheme = window.matchMedia('(prefers-color-scheme: dark)');
let themeChoice = 'system';
try { themeChoice = localStorage.getItem('frifim-prototype-theme') || 'system'; } catch { /* Themes still work without storage. */ }
if (!['system', 'light', 'dark'].includes(themeChoice)) themeChoice = 'system';
function applyTheme() {
  const theme = themeChoice === 'system' ? (mediaTheme.matches ? 'dark' : 'light') : themeChoice;
  document.documentElement.dataset.theme = theme;
  document.querySelectorAll('.brand-logo').forEach((logo) => { logo.src = `assets/logo-${theme}.svg`; });
  document.querySelector('#theme-icon use').setAttribute('href', `#i-${{ system: 'monitor', light: 'sun', dark: 'moon' }[themeChoice]}`);
  document.querySelectorAll('[data-theme-choice]').forEach((button) => button.setAttribute('aria-pressed', String(button.dataset.themeChoice === themeChoice)));
}
mediaTheme.addEventListener('change', applyTheme);

const modal = document.getElementById('modal');
const modalContent = document.getElementById('modal-content');
const field = (label, input, wide = false, hint = '') => `<label class="form-field ${wide ? 'wide' : ''}">${label}${input}${hint ? `<small>${hint}</small>` : ''}</label>`;
const textInput = (name, placeholder = '', value = '') => `<input name="${name}" placeholder="${escapeHTML(placeholder)}" value="${escapeHTML(locale.t(value))}">`;
const textarea = (name, placeholder = '', value = '') => `<textarea name="${name}" placeholder="${escapeHTML(placeholder)}">${escapeHTML(locale.t(value))}</textarea>`;
const select = (name, options, value) => `<select name="${name}">${options.map(([key, label]) => option(key, label, value)).join('')}</select>`;
const toggleField = (label, hint, name, checked = false, disabled = false) => `<label class="form-check ${disabled ? 'disabled-field' : ''}"><span><strong>${label}</strong><small>${hint}</small></span><input name="${name}" type="checkbox" class="toggle" ${checked ? 'checked' : ''} ${disabled ? 'disabled' : ''}></label>`;
function searchPicker(name, choices, value, label, compact = false) {
  const chosen = choices.find(([key]) => key === value);
  const display = compact ? value : chosen?.[1] || value;
  return `<div class="search-picker ${compact ? 'compact-picker' : ''}" data-picker="${name}" data-short-label="${compact}"><input type="hidden" name="${name}" value="${escapeHTML(value)}"><details class="picker-details"><summary class="picker-trigger" aria-label="${escapeHTML(label)}"><span class="picker-value">${escapeHTML(display)}</span>${icon('down', 'tiny')}</summary><div class="picker-menu"><input type="search" class="picker-search" placeholder="Pesquisar…" aria-label="Buscar ${escapeHTML(label.toLowerCase())}" autocomplete="off"><div class="picker-options">${choices.map(([key, text]) => `<button type="button" class="picker-option" data-picker-option="${escapeHTML(key)}" aria-pressed="${key === value}"><span>${escapeHTML(text)}</span>${key === value ? icon('check', 'tiny') : ''}</button>`).join('')}<p class="picker-empty" hidden>Nenhum resultado</p></div></div></details></div>`;
}
const pickerField = (label, name, choices, value, wide = false) => `<div class="form-field ${wide ? 'wide' : ''}"><span>${label}</span>${searchPicker(name, choices, value, label)}</div>`;
const form = (fields, submitText = 'Salvar') => `<form class="dialog-form"><div class="form-grid">${fields}</div><div class="dialog-actions"><button class="button secondary" type="button" data-close>Cancelar</button><button class="button primary" type="submit">${submitText}</button></div></form>`;
let modalKind = '';
let toastTimer;
function toast(message) {
  const node = document.getElementById('toast');
  node.querySelector('span').textContent = locale.t(message);
  node.hidden = false;
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => { node.hidden = true; }, 3200);
}
function openModal(kind, title, description, content) {
  modalKind = kind;
  document.querySelectorAll('details[open]').forEach((details) => { details.open = false; });
  document.getElementById('modal-title').textContent = title;
  document.getElementById('modal-description').textContent = description;
  modalContent.innerHTML = content;
  locale.translate();
  if (!modal.open) modal.showModal();
  modal.scrollTop = 0;
}
function editBudget(item) {
  const type = item?.type || 'expense';
  const rule = item?.percent ? 'percentage' : 'amount';
  const fields = [
    field('Nome do item', textInput('name', 'Ex.: Aluguel', item?.name), true),
    field('Tipo', select('type', [['expense', 'Despesa'], ['income', 'Receita']], type)),
    pickerField('Moeda', 'currency', currencyChoices, item?.currency || currentFamily.defaultCurrency),
    field('Como informar o valor', select('rule', [['amount', 'Valor'], ['percentage', 'Porcentagem da receita']], rule)),
    `<label class="form-field" id="budget-amount-field">Valor<input type="number" min="0" step="0.01" name="amount" placeholder="0,00" value="${item?.value ?? ''}"></label>`,
    `<div class="form-grid wide" id="percentage-fields" ${rule === 'percentage' ? '' : 'hidden'}>${field('Percentual (%)', `<input name="percent" type="number" min="0" step="0.1" placeholder="18" value="${item?.percent ?? ''}">`)}${field('Calculado sobre', select('basis', [['all', 'Todas as receitas'], ...sampleMonths[monthIndex].items.filter((entry) => entry.type === 'income').map((entry) => [entry.id, entry.name])], 'all'))}</div>`,
    pickerField('Fonte de pagamento', 'source', [['', 'Sem fonte'], ...currentFamily.sources.map((source) => [source.id, source.name])], item?.source || ''),
    pickerField('Situação (opcional)', 'status', statusChoices(type), item?.status || 'Pendente'),
    toggleField('Essencial', 'Necessário para a família.', 'essential', Boolean(item?.essential)),
    toggleField('Incluir no próximo mês', monthIndex === 1 ? 'Manter este item no orçamento seguinte.' : 'Disponível no mês atual.', 'nextMonth', item?.nextMonth !== false, monthIndex !== 1),
    field('Observações (opcional)', textarea('note', 'Como pagar, vencimento, se o valor é uma estimativa…', item?.note), true),
  ].join('');
  openModal('budget-item', item ? 'Editar item' : 'Novo item', sampleMonths[monthIndex].label, form(fields));
  updateBudgetFields();
}
function updateBudgetFields() {
  const rule = modalContent.querySelector('[name="rule"]');
  if (!rule) return;
  const percentage = rule.value === 'percentage';
  document.getElementById('percentage-fields').hidden = !percentage;
  document.getElementById('budget-amount-field').hidden = percentage;
}
function showBudgetNote(item) {
  openModal('budget-note', 'Observações', item.name, `<div class="dialog-body"><p class="note-content">${escapeHTML(item.note)}</p><div class="dialog-actions"><button class="button secondary" data-close>Fechar</button><button class="button primary" data-edit-budget="${item.id}">${icon('edit', 'small')} Editar item</button></div></div>`);
}
function showBudgetEssential(item) {
  openModal('budget-essential', 'Essencial', item.name, `<div class="dialog-body"><div class="essential-explanation"><span class="section-icon">${icon('shield')}</span><p>Este item está marcado como essencial para a família.</p></div><div class="dialog-actions"><button class="button secondary" data-close>Fechar</button><button class="button primary" data-edit-budget="${item.id}">${icon('edit', 'small')} Editar item</button></div></div>`);
}
function showFinanceSettings() {
  const month = sampleMonths[monthIndex];
  const groups = [['direct', 'À vista e outras fontes'], ['credit', 'Cartões de crédito']];
  const lines = groups.map(([kind, label]) => {
    const sources = currentFamily.sources.filter((source) => source.kind === kind);
    if (!sources.length) return '';
    return `<section class="source-group"><h3>${label}</h3>${sources.map((source) => {
      const entries = month.items.filter((item) => item.source === source.id && item.type === 'expense');
      const amounts = new Map();
      entries.forEach((item) => amounts.set(item.currency, (amounts.get(item.currency) || 0) + item.value));
      const total = [...amounts.entries()].map(([currency, value]) => money(value, currency)).join(' + ');
      return `<div class="source-line"><button class="source-select" data-filter-source="${source.id}"><span class="section-icon">${icon(kind === 'credit' ? 'card' : 'wallet', 'small')}</span><span><strong>${source.name}</strong><small>${entries.length} ${entries.length === 1 ? 'despesa prevista' : 'despesas previstas'}</small></span><strong class="source-amount">${total || '—'}</strong>${icon('right', 'tiny')}</button><button class="icon-button" data-edit-source="${source.id}" title="Editar fonte" aria-label="Editar ${source.name}">${icon('edit', 'small')}</button></div>`;
    }).join('')}</section>`;
  }).join('');
  const statusGroups = [['Situações de receitas', receiptStatuses], ['Situações de despesas', expenseStatuses], ['Situações neutras', commonStatuses]];
  const statusRows = statusGroups.map(([title, statuses]) => `<section class="source-group status-group"><h3>${title}</h3>${statuses.map((status) => `<div class="status-definition"><div>${statusPill(status.name)}</div><p>${status.meaning}</p></div>`).join('')}</section>`).join('');
  openModal('finance-settings', 'Configurações de finanças', currentFamily.name, `<div class="dialog-body finance-settings-body"><div class="settings-block"><h3>Moeda padrão da família</h3>${searchPicker('defaultCurrency', currencyChoices, currentFamily.defaultCurrency, 'Moeda padrão da família')}<p class="settings-hint">Selecionada inicialmente nos novos itens e nos totais.</p></div><div class="settings-block"><div class="settings-section-heading"><h3>Fontes de pagamento</h3><button class="text-button" data-dialog="new-source">${icon('plus', 'small')} Nova fonte</button></div><p class="sources-hint">Despesas previstas em ${month.label.toLowerCase()}. Toque em uma fonte para ver seus itens.</p>${lines}</div><div class="settings-block"><h3>Situações</h3><p class="settings-hint">Entenda o significado de cada situação.</p>${statusRows}</div><div class="dialog-actions"><button class="button secondary" data-close>Fechar</button></div></div>`);
}
function editSource(source) {
  openModal('source', source ? 'Editar fonte' : 'Nova fonte de pagamento', 'Use os nomes que fazem sentido para a sua família.', form([
    field('Nome', textInput('name', 'Ex.: Santander crédito', source?.name), true),
    field('Tipo', select('kind', [['direct', 'À vista ou outro'], ['credit', 'Cartão de crédito']], source?.kind || 'direct'), true),
  ].join('')));
}
function manageFamilies() {
  openModal('manage-families', 'Suas famílias', 'Escolha o espaço que quer organizar.', `<div class="dialog-body">${families.map((family) => `<div class="family-choice"><button class="source-select" data-switch-family="${family.id}"><span class="section-icon">${icon('home', 'small')}</span><span><strong>${family.name}</strong><small>${family.members.length} membros</small></span>${family.id === currentFamily.id ? '<span class="pill neutral">Atual</span>' : icon('right', 'small')}</button></div>`).join('')}<div class="dialog-actions"><button class="button secondary" data-dialog="family-settings">Configurações da atual</button><button class="button primary" data-dialog="new-family">${icon('plus', 'small')} Nova família</button></div></div>`);
}
function familySettings() {
  const members = currentFamily.members.map((name, index) => `<div class="family-member"><span class="avatar ${index ? 'second-avatar' : ''}">${name[0]}</span><div><strong>${name}</strong><small>Membro</small></div><span class="pill neutral">${index ? 'Acesso integral' : 'Você'}</span></div>`).join('');
  openModal('family-settings', currentFamily.name, 'Configurações da família', `<div class="dialog-body"><div class="family-settings-name"><strong>Nome da família</strong><button class="text-button" data-dialog="rename-family">Editar nome</button></div>${members}<div class="dialog-actions"><button class="button secondary" data-dialog="manage-families">Suas famílias</button><button class="button primary" data-dialog="invite">${icon('plus', 'small')} Convidar membro</button></div></div>`);
}
function accountSettings() {
  openModal('account-settings', 'Sua conta', 'Preferências pessoais', `<div class="dialog-body"><div class="form-grid">${field('Idioma da interface', select('accountLanguage', locale.languageOptions, locale.getPreference()), true)}${field('Aparência', select('accountTheme', [['system', 'Sistema'], ['light', 'Claro'], ['dark', 'Escuro']], themeChoice), true)}</div><div class="account-settings-links"><button class="account-settings-link" data-dialog="manage-families">${icon('users')} Gerenciar famílias ${icon('right', 'small')}</button><a class="account-settings-link" href="index.html">${icon('up-right')} Sair ${icon('right', 'small')}</a></div><div class="dialog-actions"><button class="button secondary" data-close>Fechar</button></div></div>`);
}
function changeLanguage(choice) {
  locale.setPreference(choice);
  currencyChoices = localizedCurrencyChoices();
  renderFamily();
  renderHome();
  renderShopping();
  renderBudget();
  accountSettings();
  locale.translate();
  document.title = `Frifim — ${document.getElementById('top-page').textContent}`;
}
function shoppingItemForm(item) {
  const list = activeList();
  openModal('shopping-item', item ? 'Editar item' : 'Adicionar item', list.name, form([
    field('Produto', textInput('name', 'Ex.: Azeite extra virgem', item?.name), true),
    field('Seção', select('section', list.sections.map((section) => [section.name, section.name]), list.sections.find((section) => section.items.includes(item))?.name || list.sections[0].name)),
    field('Quantidade (opcional)', textInput('quantity', 'Ex.: 2 un. ou 500 g', item?.quantity)),
    field(`Preço total (${list.currency}, opcional)`, `<input name="price" type="number" min="0" step="0.01" placeholder="0,00" value="${item?.price ?? ''}">`),
    field('Situação', select('status', Object.entries(itemStatus), item?.status || 'pending')),
    field('Observações (opcional)', textarea('note', 'Marca, tamanho, sabor…', item?.note), true),
    field('Foto de referência (opcional)', '<input type="file" name="photo" accept="image/*">', true, 'Uma foto da embalagem ou marca preferida.'),
  ].join(''), item ? 'Salvar' : 'Adicionar item'));
}
function shoppingListForm(kind) {
  const list = activeList();
  const editing = kind === 'list-settings';
  const duplicate = kind === 'duplicate-list';
  const label = editing ? 'Editar lista' : duplicate ? 'Duplicar lista' : 'Nova lista';
  openModal(kind, label, editing ? 'Configurações da lista compartilhada' : duplicate ? 'Crie uma cópia independente desta lista.' : 'Uma lista compartilhada, pronta para reutilizar.', form([
    field('Nome da lista', textInput('name', 'Ex.: Compras semanais', editing ? list.name : duplicate ? `${list.name} (cópia)` : ''), true),
    field('Moeda dos preços', `<select name="currency">${currencySelect(editing || duplicate ? list.currency : 'EUR')}</select>`, true, 'Todos os preços informados nesta lista serão nessa moeda.'),
    duplicate ? toggleField('Reabrir todos os itens', 'Começar a nova lista com os itens pendentes.', 'reset', true) : '',
  ].join(''), editing ? 'Salvar' : 'Criar lista'));
}
function openNamedDialog(kind) {
  if (kind === 'budget-item') return editBudget();
  if (kind === 'shopping-item') return shoppingItemForm();
  if (['new-list', 'duplicate-list', 'list-settings'].includes(kind)) return shoppingListForm(kind);
  if (kind === 'new-section') return openModal(kind, 'Nova seção', activeList().name, form(field('Nome da seção', textInput('name', 'Ex.: Congelados'), true), 'Criar seção'));
  if (kind === 'finance-settings') return showFinanceSettings();
  if (kind === 'new-source') return editSource();
  if (kind === 'manage-families') return manageFamilies();
  if (kind === 'family-settings') return familySettings();
  if (kind === 'account-settings') return accountSettings();
  if (kind === 'new-family' || kind === 'rename-family') return openModal(kind, kind === 'new-family' ? 'Nova família' : 'Editar nome da família', 'Cada família tem seus próprios dados compartilhados.', form(field('Nome da família', textInput('name', 'Ex.: Nossa casa', kind === 'rename-family' ? currentFamily.name : ''), true), kind === 'new-family' ? 'Criar família' : 'Salvar'));
  if (kind === 'invite') return openModal(kind, 'Convidar membro', 'O novo membro terá acesso à organização da casa.', form(field('E-mail', '<input type="email" name="email" placeholder="nome@exemplo.com">', true), 'Enviar convite'));
}
function showShoppingStatus(item) {
  openModal('item-status', item.name, 'Alterar situação nesta lista', `<div class="dialog-body">${Object.entries(itemStatus).map(([key, name]) => `<button class="status-choice" data-set-item-status="${key}" data-target-item="${item.id}"><span><strong>${name}</strong><small>${{ pending: 'Volta para o início da seção', bought: 'Item já colocado no carrinho', skipped: 'Não precisamos comprar desta vez', missing: 'Não encontrei o produto' }[key]}</small></span>${item.status === key ? statusPill('Ciente').replace('Ciente', 'Selecionado') : ''}</button>`).join('')}<div class="dialog-actions"><button class="button secondary" data-close>Fechar</button><button class="button primary" data-edit-shopping="${item.id}">${icon('edit', 'small')} Editar item</button></div></div>`);
}
const findShoppingItem = (id) => allItems(activeList()).find((item) => item.id === id);
const findBudgetItem = (id) => sampleMonths[monthIndex].items.find((item) => item.id === id);

// Only view transitions, sample statuses and native dialogs are interactive.
document.addEventListener('click', (event) => {
  const button = event.target.closest('button, a');
  if (!button) return;
  const data = button.dataset;
  if (data.pickerOption !== undefined) {
    const picker = button.closest('.search-picker');
    const input = picker.querySelector('input[type=hidden]');
    input.value = data.pickerOption;
    const label = button.querySelector('span').textContent;
    picker.querySelector('.picker-value').textContent = picker.dataset.shortLabel === 'true' ? input.value : label;
    picker.querySelectorAll('.picker-option').forEach((choice) => {
      const chosen = choice === button;
      choice.setAttribute('aria-pressed', String(chosen));
      const existingIcon = choice.querySelector('svg');
      if (existingIcon) existingIcon.remove();
      if (chosen) choice.insertAdjacentHTML('beforeend', icon('check', 'tiny'));
    });
    picker.querySelector('details').open = false;
    input.dispatchEvent(new Event('change', { bubbles: true }));
    return;
  }
  if (data.themeChoice) {
    themeChoice = data.themeChoice;
    try { localStorage.setItem('frifim-prototype-theme', themeChoice); } catch { /* No storage required. */ }
    applyTheme();
    button.closest('details').open = false;
  }
  if (data.dialog) openNamedDialog(data.dialog);
  if (data.close !== undefined) modal.close();
  if (data.switchFamily) switchFamily(data.switchFamily);
  if (button.id === 'previous-month' && monthIndex > 0) { monthIndex--; renderBudget(); }
  if (button.id === 'next-month' && monthIndex < sampleMonths.length - 1) { monthIndex++; renderBudget(); }
  if (button.id === 'current-month') { monthIndex = 1; renderBudget(); }
  if (data.editBudget) editBudget(findBudgetItem(data.editBudget));
  if (data.budgetNote) showBudgetNote(findBudgetItem(data.budgetNote));
  if (data.budgetEssential) showBudgetEssential(findBudgetItem(data.budgetEssential));
  if (data.editSource) editSource(paymentSource(data.editSource));
  if (data.filterSource) { sourceFilter = data.filterSource; renderBudget(); modal.close(); }
  if (data.action === 'clear-source') { sourceFilter = ''; renderBudget(); }
  if (data.checkItem) {
    const item = findShoppingItem(data.checkItem);
    item.status = item.status === 'pending' ? 'bought' : 'pending';
    renderShopping();
  }
  if (data.itemStatus) showShoppingStatus(findShoppingItem(data.itemStatus));
  if (data.editShopping) shoppingItemForm(findShoppingItem(data.editShopping));
  if (data.photoItem) {
    const item = findShoppingItem(data.photoItem);
    openModal('photo', item.name, 'Foto de referência', `<div class="dialog-body"><div class="photo-preview">${icon('image')}<p>Exemplo de espaço para foto da embalagem</p></div><p class="dialog-note">${item.note || 'Foto adicionada pela família.'}</p><div class="dialog-actions"><button class="button secondary" data-close>Fechar</button><button class="button primary" data-edit-shopping="${item.id}">Editar foto</button></div></div>`);
  }
  if (data.setItemStatus) { findShoppingItem(data.targetItem).status = data.setItemStatus; renderShopping(); modal.close(); }
  if (data.action === 'reset-list') {
    button.closest('details').open = false;
    openModal('reset-list', 'Desmarcar todos os itens?', activeList().name, `<div class="dialog-body"><p>Todos os produtos voltarão a ficar pendentes, mantendo as seções, quantidades e detalhes.</p><div class="dialog-actions"><button class="button secondary" data-close>Cancelar</button><button class="button primary" data-action="confirm-reset">Desmarcar todos</button></div></div>`);
  }
  if (data.action === 'confirm-reset') { allItems(activeList()).forEach((item) => { item.status = 'pending'; }); renderShopping(); modal.close(); toast('Lista pronta para a próxima compra.'); }
});
modalContent.addEventListener('change', (event) => {
  if (event.target.name === 'rule') updateBudgetFields();
  if (event.target.name === 'type') {
    const status = modalContent.querySelector('[data-picker="status"]');
    if (status) {
      status.outerHTML = searchPicker('status', statusChoices(event.target.value), 'Pendente', 'Situação');
      locale.translate();
    }
  }
});
document.addEventListener('change', (event) => {
  const control = event.target;
  if (control.name === 'accountLanguage') changeLanguage(control.value);
  if (control.name === 'accountTheme') {
    themeChoice = control.value;
    try { localStorage.setItem('frifim-prototype-theme', themeChoice); } catch { /* No storage required. */ }
    applyTheme();
  }
  if (control.name === 'displayCurrency') {
    displayCurrency = control.value;
    renderBudget();
  }
  if (control.name === 'defaultCurrency') {
    currentFamily.defaultCurrency = control.value;
    displayCurrency = control.value;
    try { localStorage.setItem(`frifim-prototype-currency-${currentFamily.id}`, control.value); } catch { /* No storage required. */ }
    renderBudget();
    renderHome();
    toast('Moeda padrão atualizada.');
  }
  if (control.dataset.budgetStatus) {
    findBudgetItem(control.dataset.budgetStatus).status = control.value;
    renderBudget();
    renderHome();
  }
  if (control.dataset.nextMonth && monthIndex === 1) {
    const item = findBudgetItem(control.dataset.nextMonth);
    item.nextMonth = control.checked;
    if (monthIndex === 1) {
      const next = sampleMonths[2];
      next.items = next.items.filter((entry) => entry.id !== item.id);
      if (item.nextMonth) next.items.push({ ...item, status: item.status === 'Automático' ? 'Automático' : 'Pendente' });
    }
  }
});
const normalizeSearch = (text) => text.normalize('NFD').replace(/[\u0300-\u036f]/g, '').toLowerCase();
function filterPicker(search) {
  const picker = search.closest('.search-picker');
  const query = normalizeSearch(search.value.trim());
  let matches = 0;
  picker.querySelectorAll('.picker-option').forEach((button) => {
    button.hidden = !normalizeSearch(button.textContent).includes(query);
    if (!button.hidden) matches++;
  });
  picker.querySelector('.picker-empty').hidden = matches > 0;
}
document.addEventListener('input', (event) => {
  if (event.target.classList.contains('picker-search')) filterPicker(event.target);
});
document.addEventListener('toggle', (event) => {
  const details = event.target;
  if (!details.matches('.picker-details') || !details.open) return;
  const search = details.querySelector('.picker-search');
  search.value = '';
  filterPicker(search);
  if (window.matchMedia('(pointer: fine)').matches) search.focus();
}, true);
modalContent.addEventListener('submit', (event) => {
  event.preventDefault();
  toast('Interação demonstrada. Os dados são ilustrativos.');
  modal.close();
});
modal.addEventListener('click', (event) => { if (event.target === modal) modal.close(); });
document.addEventListener('click', (event) => { document.querySelectorAll('details[open]').forEach((details) => { if (!details.contains(event.target)) details.open = false; }); });

applyTheme();
renderShopping();
renderFamily();
renderHome();
renderBudget();
showPage();
