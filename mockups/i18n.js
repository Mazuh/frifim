// The standalone prototype's message catalogue. Translation keys are its original Portuguese copy.
(() => {
  const messages = [
    ['Início', 'Home', 'Inicio'], ['Finanças', 'Finances', 'Finanzas'], ['Compras', 'Shopping', 'Compras'],
    ['Configurações', 'Settings', 'Configuración'], ['Conta', 'Account', 'Cuenta'], ['Sua conta', 'Your account', 'Tu cuenta'],
    ['Preferências pessoais', 'Personal preferences', 'Preferencias personales'], ['Idioma', 'Language', 'Idioma'],
    ['Idioma da interface', 'Interface language', 'Idioma de la interfaz'], ['Aparência', 'Appearance', 'Apariencia'],
    ['Sistema', 'System', 'Sistema'], ['Claro', 'Light', 'Claro'], ['Escuro', 'Dark', 'Oscuro'], ['Sair', 'Sign out', 'Cerrar sesión'],
    ['Navegação', 'Navigation', 'Navegación'], ['Navegação principal', 'Main navigation', 'Navegación principal'],
    ['Frifim, início', 'Frifim, home', 'Frifim, inicio'], ['Protótipo de interface', 'Interface prototype', 'Prototipo de interfaz'],
    ['Nossa casa', 'Our home', 'Nuestra casa'], ['Casa dos pais', 'Parents’ home', 'Casa de los padres'],
    ['Membros da família', 'Family members', 'Miembros de la familia'], ['Membro', 'Member', 'Miembro'], ['Você', 'You', 'Tú'],
    ['Acesso integral', 'Full access', 'Acceso completo'], ['Atual', 'Current', 'Actual'],
    ['Gerenciar famílias', 'Manage households', 'Gestionar hogares'], ['Nova família', 'New household', 'Nuevo hogar'],
    ['Suas famílias', 'Your households', 'Tus hogares'], ['Configurações da família', 'Household settings', 'Configuración del hogar'],
    ['Nome da família', 'Household name', 'Nombre del hogar'], ['Editar nome', 'Edit name', 'Editar nombre'],
    ['Editar nome da família', 'Edit household name', 'Editar nombre del hogar'], ['Configurações da atual', 'Current household settings', 'Configuración del hogar actual'],
    ['Escolha o espaço que quer organizar.', 'Choose the household to organize.', 'Elige el hogar que quieres organizar.'],
    ['Cada família tem seus próprios dados compartilhados.', 'Each household has its own shared data.', 'Cada hogar tiene sus propios datos compartidos.'],
    ['Criar família', 'Create household', 'Crear hogar'], ['Convidar membro', 'Invite member', 'Invitar miembro'],
    ['Enviar convite', 'Send invitation', 'Enviar invitación'], ['O novo membro terá acesso à organização da casa.', 'The new member will have access to the household.', 'El nuevo miembro tendrá acceso al hogar.'],
    ['O que precisa da sua atenção hoje.', 'What needs your attention today.', 'Lo que requiere tu atención hoy.'],
    ['Segunda-feira, 28 de dezembro', 'Monday, December 28', 'Lunes, 28 de diciembre'],
    ['Finanças de dezembro', 'December finances', 'Finanzas de diciembre'], ['Dezembro de 2026', 'December 2026', 'Diciembre de 2026'],
    ['Novembro de 2026', 'November 2026', 'Noviembre de 2026'], ['Janeiro de 2027', 'January 2027', 'Enero de 2027'],
    ['Histórico', 'Past month', 'Mes anterior'], ['Mês atual', 'Current month', 'Mes actual'], ['Planejado', 'Planned', 'Previsto'],
    ['Mês anterior', 'Previous month', 'Mes anterior'], ['Próximo mês', 'Next month', 'Mes siguiente'], ['Ir para mês atual', 'Go to current month', 'Ir al mes actual'],
    ['Ver detalhes', 'View details', 'Ver detalles'], ['Ver todos', 'View all', 'Ver todos'],
    ['Sobra prevista', 'Expected surplus', 'Excedente previsto'], ['Orçamento positivo', 'Positive budget', 'Presupuesto positivo'],
    ['Receita prevista', 'Expected income', 'Ingresos previstos'], ['Despesas', 'Expenses', 'Gastos'], ['Disponível', 'Available', 'Disponible'],
    ['Pagamentos para revisar', 'Payments to review', 'Pagos por revisar'], ['Totais previstos', 'Planned totals', 'Totales previstos'],
    ['Em', 'In', 'En'], ['Receitas', 'Income', 'Ingresos'], ['Sobra', 'Surplus', 'Excedente'],
    ['Câmbio ilustrativo · Apenas os totais são convertidos.', 'Illustrative exchange rates · Only totals are converted.', 'Tipos de cambio ilustrativos · Solo se convierten los totales.'],
    ['Cotação indisponível neste protótipo. Os itens mantêm seus valores originais.', 'Exchange rate unavailable in this prototype. Items keep their original values.', 'Tipo de cambio no disponible en este prototipo. Los elementos conservan sus importes originales.'],
    ['Moeda dos totais', 'Totals currency', 'Moneda de los totales'], ['Itens do mês', 'Monthly items', 'Elementos del mes'],
    ['Item', 'Item', 'Elemento'], ['Valor', 'Amount', 'Importe'], ['Pagamento', 'Payment', 'Pago'], ['Situação', 'Status', 'Estado'],
    ['Novo item', 'New item', 'Nuevo elemento'], ['Editar item', 'Edit item', 'Editar elemento'], ['Adicionar item', 'Add item', 'Añadir elemento'],
    ['Nome do item', 'Item name', 'Nombre del elemento'], ['Tipo', 'Type', 'Tipo'], ['Despesa', 'Expense', 'Gasto'], ['Receita', 'Income', 'Ingreso'],
    ['Moeda', 'Currency', 'Moneda'], ['Como informar o valor', 'Amount method', 'Método de importe'], ['Porcentagem da receita', 'Percentage of income', 'Porcentaje de ingresos'],
    ['Percentual (%)', 'Percentage (%)', 'Porcentaje (%)'], ['Calculado sobre', 'Based on', 'Calculado sobre'], ['Todas as receitas', 'All income', 'Todos los ingresos'],
    ['Fonte de pagamento', 'Payment source', 'Fuente de pago'], ['Fontes de pagamento', 'Payment sources', 'Fuentes de pago'], ['Sem fonte', 'No source', 'Sin fuente'],
    ['Situação (opcional)', 'Status (optional)', 'Estado (opcional)'], ['Essencial', 'Essential', 'Esencial'], ['Necessário para a família.', 'Necessary for the household.', 'Necesario para el hogar.'],
    ['Este item está marcado como essencial para a família.', 'This item is marked as essential for the household.', 'Este elemento está marcado como esencial para el hogar.'],
    ['Incluir no próximo mês', 'Include next month', 'Incluir el mes siguiente'], ['Manter este item no orçamento seguinte.', 'Keep this item in the next budget.', 'Mantener este elemento en el presupuesto siguiente.'],
    ['Disponível no mês atual.', 'Available in the current month.', 'Disponible en el mes actual.'], ['Disponível no mês atual', 'Available in the current month', 'Disponible en el mes actual'],
    ['Observações', 'Notes', 'Observaciones'], ['Observações (opcional)', 'Notes (optional)', 'Observaciones (opcionales)'],
    ['Como pagar, vencimento, se o valor é uma estimativa…', 'How to pay, due date, whether it is an estimate…', 'Cómo pagar, vencimiento, si es una estimación…'],
    ['Configurações de finanças', 'Finance settings', 'Configuración de finanzas'], ['Moeda padrão da família', 'Default household currency', 'Moneda predeterminada del hogar'],
    ['Selecionada inicialmente nos novos itens e nos totais.', 'Initially selected for new items and totals.', 'Seleccionada inicialmente para los elementos y totales.'],
    ['Nova fonte', 'New source', 'Nueva fuente'], ['Nova fonte de pagamento', 'New payment source', 'Nueva fuente de pago'], ['Editar fonte', 'Edit source', 'Editar fuente'],
    ['À vista e outras fontes', 'Immediate and other sources', 'Al contado y otras fuentes'], ['Cartões de crédito', 'Credit cards', 'Tarjetas de crédito'],
    ['À vista ou outro', 'Immediate or other', 'Al contado u otro'], ['Cartão de crédito', 'Credit card', 'Tarjeta de crédito'],
    ['Use os nomes que fazem sentido para a sua família.', 'Use names that make sense for your household.', 'Usa nombres que tengan sentido para tu hogar.'],
    ['Situações', 'Statuses', 'Estados'], ['Entenda o significado de cada situação.', 'Understand what each status means.', 'Entiende el significado de cada estado.'],
    ['Situações de receitas', 'Income statuses', 'Estados de ingresos'], ['Situações de despesas', 'Expense statuses', 'Estados de gastos'], ['Situações neutras', 'Neutral statuses', 'Estados neutros'],
    ['Recebido', 'Received', 'Recibido'], ['Recebido a menos', 'Received less', 'Recibido de menos'], ['Recebido a mais', 'Received more', 'Recibido de más'],
    ['Pago', 'Paid', 'Pagado'], ['Pago a menos', 'Paid less', 'Pagado de menos'], ['Pago a mais', 'Paid more', 'Pagado de más'],
    ['Pendente', 'Pending', 'Pendiente'], ['Automático', 'Automatic', 'Automático'], ['Ciente', 'Acknowledged', 'Revisado'], ['Não ocorreu', 'Did not occur', 'No ocurrió'],
    ['A receita foi recebida conforme o orçamento.', 'Income was received as budgeted.', 'El ingreso se recibió según el presupuesto.'],
    ['O valor recebido foi menor que o previsto.', 'Less was received than expected.', 'Se recibió menos de lo previsto.'],
    ['O valor recebido foi maior que o previsto.', 'More was received than expected.', 'Se recibió más de lo previsto.'],
    ['A despesa foi paga conforme o orçamento.', 'The expense was paid as budgeted.', 'El gasto se pagó según el presupuesto.'],
    ['O valor pago foi menor que o previsto.', 'Less was paid than expected.', 'Se pagó menos de lo previsto.'],
    ['O valor pago foi maior que o previsto.', 'More was paid than expected.', 'Se pagó más de lo previsto.'],
    ['Ainda requer atenção ou confirmação.', 'Still needs attention or confirmation.', 'Todavía requiere atención o confirmación.'],
    ['A movimentação está prevista para acontecer automaticamente.', 'The payment or receipt is expected to happen automatically.', 'Se espera que el movimiento ocurra automáticamente.'],
    ['O orçamento foi considerado. Não exige confirmação individual.', 'The budget has been acknowledged. No individual confirmation is required.', 'Se ha revisado el presupuesto. No requiere confirmación individual.'],
    ['A movimentação prevista não aconteceu ou foi dispensada neste mês.', 'The planned payment or receipt did not happen or was skipped this month.', 'El movimiento previsto no ocurrió o se omitió este mes.'],
    ['0,00', '0.00', '0,00'], ['Nome', 'Name', 'Nombre'], ['E-mail', 'Email', 'Correo electrónico'], ['Pesquisar…', 'Search…', 'Buscar…'], ['Nenhum resultado', 'No results', 'Sin resultados'],
    ['Nenhum item nessa seleção.', 'No items in this selection.', 'No hay elementos en esta selección.'],
    ['Fechar', 'Close', 'Cerrar'], ['Salvar', 'Save', 'Guardar'], ['Cancelar', 'Cancel', 'Cancelar'],
    ['Moeda padrão atualizada.', 'Default currency updated.', 'Moneda predeterminada actualizada.'],
    ['Interação demonstrada. Os dados são ilustrativos.', 'Interaction previewed. Data is illustrative.', 'Interacción de demostración. Los datos son ilustrativos.'],
    ['Listas de compras', 'Shopping lists', 'Listas de compras'], ['Compartilhadas com a família', 'Shared with the household', 'Compartidas con el hogar'], ['Abrir compras', 'Open shopping', 'Abrir compras'],
    ['Listas da casa, sempre disponíveis para todos.', 'Household lists, always available to everyone.', 'Listas del hogar, siempre disponibles para todos.'],
    ['Minhas listas', 'My lists', 'Mis listas'], ['Nova lista', 'New list', 'Nueva lista'], ['Adicionar lista', 'Add list', 'Añadir lista'],
    ['Compras semanais', 'Weekly shopping', 'Compra semanal'], ['Compras mensais', 'Monthly shopping', 'Compra mensual'], ['Farmácia', 'Pharmacy', 'Farmacia'], ['Feira', 'Market', 'Mercado'],
    ['Compartilhada', 'Shared', 'Compartida'], ['Itens resolvidos', 'Resolved items', 'Elementos resueltos'], ['Opções da lista', 'List options', 'Opciones de la lista'],
    ['Desmarcar todos', 'Uncheck all', 'Desmarcar todos'], ['Desmarcar todos os itens?', 'Uncheck all items?', '¿Desmarcar todos los elementos?'], ['Duplicar lista', 'Duplicate list', 'Duplicar lista'], ['Editar lista', 'Edit list', 'Editar lista'],
    ['Nova seção', 'New section', 'Nueva sección'], ['Seção', 'Section', 'Sección'], ['Nome da seção', 'Section name', 'Nombre de la sección'], ['Criar seção', 'Create section', 'Crear sección'],
    ['Produto', 'Product', 'Producto'], ['Quantidade (opcional)', 'Quantity (optional)', 'Cantidad (opcional)'], ['Marca, tamanho, sabor…', 'Brand, size, flavor…', 'Marca, tamaño, sabor…'], ['Foto de referência (opcional)', 'Reference photo (optional)', 'Foto de referencia (opcional)'],
    ['Uma foto da embalagem ou marca preferida.', 'A photo of the preferred packaging or brand.', 'Una foto del envase o de la marca preferida.'],
    ['Foto de referência', 'Reference photo', 'Foto de referencia'], ['Exemplo de espaço para foto da embalagem', 'Example packaging photo area', 'Ejemplo de espacio para una foto del envase'],
    ['Foto adicionada pela família.', 'Photo added by the household.', 'Foto añadida por el hogar.'], ['Editar foto', 'Edit photo', 'Editar foto'],
    ['Comprado', 'Purchased', 'Comprado'], ['Dispensado', 'Skipped', 'Omitido'], ['Não encontrado', 'Not found', 'No encontrado'], ['Selecionado', 'Selected', 'Seleccionado'],
    ['Alterar situação nesta lista', 'Change status in this list', 'Cambiar estado en esta lista'],
    ['Volta para o início da seção', 'Move to the top of the section', 'Vuelve al inicio de la sección'], ['Item já colocado no carrinho', 'Item already in the cart', 'Elemento ya en el carrito'],
    ['Não precisamos comprar desta vez', 'We do not need this item this time', 'No necesitamos comprarlo esta vez'], ['Não encontrei o produto', 'Could not find the product', 'No encontré el producto'],
    ['Marcar comprado', 'Mark purchased', 'Marcar comprado'], ['Reabrir', 'Reopen', 'Reabrir'],
    ['Configurações da lista compartilhada', 'Shared list settings', 'Configuración de la lista compartida'],
    ['Crie uma cópia independente desta lista.', 'Create an independent copy of this list.', 'Crea una copia independiente de esta lista.'],
    ['Uma lista compartilhada, pronta para reutilizar.', 'A shared list, ready to reuse.', 'Una lista compartida, lista para reutilizar.'], ['Nome da lista', 'List name', 'Nombre de la lista'],
    ['Moeda dos preços', 'Price currency', 'Moneda de los precios'], ['Todos os preços informados nesta lista serão nessa moeda.', 'All prices in this list use this currency.', 'Todos los precios de esta lista utilizan esta moneda.'],
    ['Reabrir todos os itens', 'Reopen all items', 'Reabrir todos los elementos'], ['Começar a nova lista com os itens pendentes.', 'Start the new list with pending items.', 'Empezar la nueva lista con los elementos pendientes.'], ['Criar lista', 'Create list', 'Crear lista'],
    ['Todos os produtos voltarão a ficar pendentes, mantendo as seções, quantidades e detalhes.', 'All products will become pending again, keeping their sections, quantities, and details.', 'Todos los productos volverán a estar pendientes, conservando las secciones, cantidades y detalles.'],
    ['Lista pronta para a próxima compra.', 'List ready for the next shopping trip.', 'Lista lista para la próxima compra.'],
    ['Renda do trabalho', 'Work income', 'Ingresos del trabajo'], ['Aluguel', 'Rent', 'Alquiler'], ['Imposto sobre renda', 'Income tax', 'Impuesto sobre la renta'],
    ['Contribuição social', 'Social contribution', 'Cotización social'], ['Plano de saúde', 'Health insurance', 'Seguro médico'], ['Energia elétrica', 'Electricity', 'Electricidad'],
    ['Supermercado', 'Groceries', 'Supermercado'], ['Entretenimento', 'Entertainment', 'Ocio'], ['Celular no Brasil', 'Mobile phone in Brazil', 'Móvil en Brasil'], ['Transporte da mudança', 'Moving transport', 'Transporte de mudanza'],
    ['Renda familiar', 'Household income', 'Ingresos del hogar'], ['Condomínio', 'Condo fees', 'Comunidad de propietarios'], ['Conta USD', 'USD account', 'Cuenta USD'],
    ['Santander débito', 'Santander debit', 'Santander débito'], ['Inter débito', 'Inter debit', 'Inter débito'], ['Santander crédito', 'Santander credit', 'Santander crédito'], ['Inter crédito', 'Inter credit', 'Inter crédito'], ['Banco débito', 'Bank debit', 'Banco débito'], ['Banco crédito', 'Bank credit', 'Banco crédito'],
    ['Receita em dólar. Pode variar com a carga horária. Recebimento no começo do mês.', 'USD income. May vary with hours worked. Received at the start of the month.', 'Ingresos en dólares. Pueden variar según las horas trabajadas. Se reciben a principios de mes.'],
    ['Valor fixo. Débito automático no dia 2.', 'Fixed amount. Automatic debit on the 2nd.', 'Importe fijo. Domiciliación el día 2.'],
    ['18% da renda do trabalho. Conferir a guia de pagamento antes do fim do mês.', '18% of work income. Review the payment notice before the end of the month.', '18 % de los ingresos del trabajo. Revisar la orden de pago antes de fin de mes.'],
    ['Cobrança automática no fim do mês.', 'Automatic charge at the end of the month.', 'Cargo automático a finales de mes.'],
    ['Conferir a cobrança no aplicativo da operadora. Vencimento dia 31.', 'Check the bill in the provider’s app. Due on the 31st.', 'Consultar el recibo en la aplicación del proveedor. Vence el día 31.'],
    ['Valor estimado. Costuma variar com a estação.', 'Estimated amount. Usually varies with the season.', 'Importe estimado. Suele variar según la estación.'],
    ['Teto mensal para compras de alimentação e higiene.', 'Monthly limit for food and hygiene shopping.', 'Límite mensual para alimentación e higiene.'],
    ['Estimativa para passeios e restaurantes.', 'Estimate for outings and restaurants.', 'Estimación para salidas y restaurantes.'], ['Último pagamento da mudança.', 'Final moving payment.', 'Último pago de la mudanza.'], ['Boleto mensal, dia 10.', 'Monthly bill, due on the 10th.', 'Recibo mensual, día 10.'],
    ['Hortifruti', 'Produce', 'Frutas y verduras'], ['Carnes, frios e laticínios', 'Meat, deli and dairy', 'Carnes, embutidos y lácteos'], ['Higiene e limpeza', 'Hygiene and cleaning', 'Higiene y limpieza'], ['Despensa', 'Pantry', 'Despensa'], ['Limpeza', 'Cleaning', 'Limpieza'], ['Cuidados', 'Personal care', 'Cuidado personal'],
    ['Tomate', 'Tomatoes', 'Tomate'], ['Banana', 'Bananas', 'Plátanos'], ['Maçã', 'Apples', 'Manzanas'], ['Alface', 'Lettuce', 'Lechuga'], ['Peito de frango', 'Chicken breast', 'Pechuga de pollo'], ['Iogurte natural', 'Plain yogurt', 'Yogur natural'], ['Leite integral', 'Whole milk', 'Leche entera'], ['Sabonete líquido', 'Liquid soap', 'Jabón líquido'], ['Pasta de dentes', 'Toothpaste', 'Pasta de dientes'],
    ['Arroz', 'Rice', 'Arroz'], ['Azeite extra virgem', 'Extra virgin olive oil', 'Aceite de oliva virgen extra'], ['Café', 'Coffee', 'Café'], ['Massa', 'Pasta', 'Pasta'], ['Detergente', 'Dish soap', 'Detergente'], ['Papel higiênico', 'Toilet paper', 'Papel higiénico'], ['Sabão para roupas', 'Laundry detergent', 'Detergente para ropa'], ['Protetor solar', 'Sunscreen', 'Protector solar'], ['Vitaminas', 'Vitamins', 'Vitaminas'], ['Curativos', 'Bandages', 'Apósitos'], ['Frutas', 'Fruit', 'Frutas'], ['Verduras', 'Vegetables', 'Verduras'],
    ['Já temos em casa', 'Already at home', 'Ya tenemos en casa'], ['Sem açúcar, pote azul', 'Unsweetened, blue container', 'Sin azúcar, envase azul'], ['Marca indisponível', 'Brand unavailable', 'Marca no disponible'], ['Garrafa de vidro', 'Glass bottle', 'Botella de cristal'], ['Ainda tem', 'Still have some', 'Todavía queda'],
    ['1 cacho', '1 bunch', '1 racimo'], ['1 pacote', '1 pack', '1 paquete'], ['3 pacotes', '3 packs', '3 paquetes'], ['12 rolos', '12 rolls', '12 rollos'], ['1 caixa', '1 box', '1 caja'],
    ['Ex.: Aluguel', 'e.g. Rent', 'P. ej. Alquiler'], ['Ex.: Santander crédito', 'e.g. Santander credit', 'P. ej. Santander crédito'], ['Ex.: Azeite extra virgem', 'e.g. Extra virgin olive oil', 'P. ej. Aceite de oliva virgen extra'], ['Ex.: 2 un. ou 500 g', 'e.g. 2 units or 500 g', 'P. ej. 2 uds. o 500 g'], ['Ex.: Compras semanais', 'e.g. Weekly shopping', 'P. ej. Compra semanal'], ['Ex.: Congelados', 'e.g. Frozen food', 'P. ej. Congelados'], ['Ex.: Nossa casa', 'e.g. Our home', 'P. ej. Nuestra casa'], ['nome@exemplo.com', 'name@example.com', 'nombre@ejemplo.com'],
    // Public entry and onboarding.
    ['A vida em casa, em ordem.', 'Home life, sorted.', 'La vida en casa, en orden.'],
    ['Finanças e listas de compras da família, em um só lugar.', 'Household finances and shopping lists, together in one place.', 'Las finanzas y las listas de compras del hogar, juntas en un solo lugar.'],
    ['Código aberto, hospedagem própria.', 'Open source. Self-hostable.', 'Código abierto. Autohospedable.'],
    ['Ver no GitHub', 'View on GitHub', 'Ver en GitHub'], ['Entrar', 'Sign in', 'Iniciar sesión'], ['Bem-vindo de volta', 'Welcome back', 'Te damos la bienvenida'],
    ['Entre para organizar sua casa.', 'Sign in to organize your household.', 'Inicia sesión para organizar tu hogar.'],
    ['Senha', 'Password', 'Contraseña'], ['Sua senha', 'Your password', 'Tu contraseña'], ['Criar conta', 'Create account', 'Crear cuenta'],
    ['Ainda não tem uma conta?', 'New to Frifim?', '¿Es tu primera vez en Frifim?'], ['Já tem uma conta?', 'Already have an account?', '¿Ya tienes una cuenta?'],
    ['Uma conta para sua casa.', 'An account for your household.', 'Una cuenta para tu hogar.'], ['Como devemos chamar você?', 'What should we call you?', '¿Cómo quieres que te llamemos?'],
    ['Nome de exibição', 'Display name', 'Nombre visible'], ['Seu nome ou apelido', 'Your name or nickname', 'Tu nombre o apodo'], ['Confirmar senha', 'Confirm password', 'Confirmar contraseña'],
    ['Criar uma senha', 'Create a password', 'Crea una contraseña'], ['Repetir senha', 'Repeat password', 'Repetir contraseña'],
    ['Código de convite (opcional)', 'Invitation code (optional)', 'Código de invitación (opcional)'], ['Código recebido', 'Enter code', 'Código recibido'],
    ['Idioma da conta', 'Account language', 'Idioma de la cuenta'], ['Usar idioma do sistema', 'Use system language', 'Usar idioma del sistema'],
    ['Data de nascimento', 'Date of birth', 'Fecha de nacimiento'],
    ['Usada apenas para verificar a idade, sem salvar a data.', 'Used only to check your age, without saving the date.', 'Se usa solo para comprobar tu edad, sin guardar la fecha.'],
    ['Informe uma data de nascimento válida.', 'Enter a valid date of birth.', 'Introduce una fecha de nacimiento válida.'],
    ['O cadastro não está disponível para sua faixa etária.', 'Registration is unavailable for your age group.', 'El registro no está disponible para tu grupo de edad.'],
    ['Entendo que o Frifim está em beta e é fornecido como está.', 'I understand that Frifim is in beta and is provided as is.', 'Entiendo que Frifim está en beta y se ofrece tal cual.'],
    ['Vamos preparar sua casa', 'Let’s set up your household', 'Vamos a preparar tu hogar'], ['Dê um nome ao espaço que você vai compartilhar.', 'Give the space you will share a name.', 'Pon un nombre al espacio que vas a compartir.'],
    ['Você poderá convidar outras pessoas depois.', 'You can invite other people later.', 'Podrás invitar a otras personas más adelante.'], ['Continuar', 'Continue', 'Continuar'],
    ['Pronto para entrar', 'Ready to join', 'Listo para unirte'], ['Seu convite vincula a conta à família.', 'Your invitation connects your account to the household.', 'Tu invitación vincula la cuenta al hogar.'],
    ['Abrir Frifim', 'Open Frifim', 'Abrir Frifim'], ['Voltar', 'Back', 'Volver'], ['Prévia beta', 'Beta preview', 'Vista previa beta'],
    ['Prévia interativa. Use dados fictícios.', 'Interactive preview. Use fictional details.', 'Vista previa interactiva. Usa datos ficticios.'],
    ['Explorar o aplicativo', 'Explore the app', 'Explorar la aplicación'],
  ];
  const languageOptions = [['system', 'Sistema'], ['en-US', 'English (US)'], ['pt-BR', 'Português (Brasil)'], ['es-ES', 'Español (España)']];
  const supported = languageOptions.slice(1).map(([code]) => code);
  const storageKey = 'frifim-prototype-language';
  let preference = 'system';
  try { preference = localStorage.getItem(storageKey) || 'system'; } catch { /* Optional browser storage. */ }
  if (!['system', ...supported].includes(preference)) preference = 'system';
  const catalogue = new Map(messages.map(([pt, en, es]) => [pt, { 'pt-BR': pt, 'en-US': en, 'es-ES': es }]));
  const detect = () => {
    for (const language of navigator.languages || [navigator.language]) {
      const base = language?.toLowerCase().split('-')[0];
      const match = supported.find((locale) => locale.toLowerCase().startsWith(`${base}-`));
      if (match) return match;
    }
    return 'en-US';
  };
  const getCode = () => preference === 'system' ? detect() : preference;
  function t(source) {
    if (typeof source !== 'string' || getCode() === 'pt-BR') return source;
    const code = getCode();
    const en = code === 'en-US';
    if (catalogue.has(source)) return catalogue.get(source)[code];
    let match;
    if ((match = source.match(/^(\d+) (?:item|itens) a comprar$/))) return en ? `${match[1]} to buy` : `${match[1]} por comprar`;
    if ((match = source.match(/^(\d+) a comprar$/))) return en ? `${match[1]} to buy` : `${match[1]} por comprar`;
    if ((match = source.match(/^(\d+) de (\d+) itens resolvidos$/))) return en ? `${match[1]} of ${match[2]} items resolved` : `${match[1]} de ${match[2]} elementos resueltos`;
    if ((match = source.match(/^Preços informados · (\d+) de (\d+) itens$/))) return en ? `Prices entered · ${match[1]} of ${match[2]} items` : `Precios indicados · ${match[1]} de ${match[2]} elementos`;
    if ((match = source.match(/^(\d+) membros$/))) return en ? `${match[1]} members` : `${match[1]} miembros`;
    if ((match = source.match(/^(\d+) (?:item|itens) em dezembro$/))) return en ? `${match[1]} ${match[1] === '1' ? 'item' : 'items'} in December` : `${match[1]} ${match[1] === '1' ? 'elemento' : 'elementos'} en diciembre`;
    if ((match = source.match(/^(\d+) despesas? previstas?$/))) return en ? `${match[1]} planned ${match[1] === '1' ? 'expense' : 'expenses'}` : `${match[1]} ${match[1] === '1' ? 'gasto previsto' : 'gastos previstos'}`;
    if ((match = source.match(/^Preço total \(([A-Z]{3}), opcional\)$/))) return en ? `Total price (${match[1]}, optional)` : `Precio total (${match[1]}, opcional)`;
    if ((match = source.match(/^Despesas previstas em (.+)\. Toque em uma fonte para ver seus itens\.$/))) {
      const month = match[1][0].toUpperCase() + match[1].slice(1);
      return en ? `Planned expenses in ${t(month)}. Select a source to see its items.` : `Gastos previstos en ${t(month)}. Selecciona una fuente para ver sus elementos.`;
    }
    if ((match = source.match(/^(Editar |Observações de |Essencial: |Incluir |Opções de |Foto de referência de |Situação de )(.+)$/))) {
      const prefixes = { 'Editar ': ['Edit ', 'Editar '], 'Observações de ': ['Notes for ', 'Observaciones de '], 'Essencial: ': ['Essential: ', 'Esencial: '], 'Incluir ': ['Include ', 'Incluir '], 'Opções de ': ['Options for ', 'Opciones de '], 'Foto de referência de ': ['Reference photo of ', 'Foto de referencia de '], 'Situação de ': ['Status of ', 'Estado de '] };
      if (match[1] === 'Incluir ' && match[2].endsWith(' no próximo mês')) return `${en ? 'Include ' : 'Incluir '}${t(match[2].replace(/ no próximo mês$/, ''))}${en ? ' next month' : ' el mes siguiente'}`;
      return prefixes[match[1]][en ? 0 : 1] + t(match[2]);
    }
    if ((match = source.match(/^Buscar (.+)$/))) return `${en ? 'Search ' : 'Buscar '}${t(match[1][0].toUpperCase() + match[1].slice(1)).toLowerCase()}`;
    if ((match = source.match(/^(\d+) un\.$/))) return en ? `${match[1]} ${match[1] === '1' ? 'unit' : 'units'}` : `${match[1]} ud${match[1] === '1' ? '.' : 's.'}`;
    if (source.includes(' · ')) return source.split(' · ').map(t).join(' · ');
    return source;
  }
  const originalText = new WeakMap();
  const originalAttributes = new WeakMap();
  function translate(root = document.body) {
    if (!root) return;
    const walker = document.createTreeWalker(root, NodeFilter.SHOW_TEXT);
    let node;
    while ((node = walker.nextNode())) {
      if (node.parentElement?.closest('script, style, textarea, [data-no-translate]')) continue;
      const previous = originalText.get(node);
      const source = previous && node.data === previous.last ? previous.source : node.data;
      const content = source.trim();
      if (!content) continue;
      const translated = source.replace(content, t(content));
      originalText.set(node, { source, last: translated });
      if (node.data !== translated) node.data = translated;
    }
    const elements = root.querySelectorAll('[title], [placeholder], [aria-label]');
    for (const element of elements) {
      const remembered = originalAttributes.get(element) || {};
      for (const attr of ['title', 'placeholder', 'aria-label']) {
        if (!element.hasAttribute(attr)) continue;
        const value = element.getAttribute(attr);
        const previous = remembered[attr];
        const source = previous && value === previous.last ? previous.source : value;
        const translated = t(source);
        remembered[attr] = { source, last: translated };
        if (value !== translated) element.setAttribute(attr, translated);
      }
      originalAttributes.set(element, remembered);
    }
    document.documentElement.lang = getCode();
  }
  const setPreference = (choice) => {
    if (!languageOptions.some(([code]) => code === choice)) return;
    preference = choice;
    try { localStorage.setItem(storageKey, preference); } catch { /* Optional browser storage. */ }
    document.documentElement.lang = getCode();
  };
  window.frifimLocale = { t, translate, getCode, setPreference, getPreference: () => preference, languageOptions };
  document.documentElement.lang = getCode();
})();
