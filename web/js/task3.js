// web/js/task3.js

async function executeTask3(mode = 'sql') {
    const tableBody = document.getElementById('task3TableBody');
    if (!tableBody) return;

    // Проставляем "Загрузка..."
    tableBody.innerHTML = '<tr><td colspan="2" class="text-center">Загрузка...</td></tr>';

    // ВАЖНО: пути совпадают с роутером Go
    // /api/task3/sql  и  /api/task3/orm
    const endpoint = mode === 'orm' ? '/task3/orm' : '/task3/sql';

    try {
        const data = await apiCall(endpoint); // apiCall из app.js

        tableBody.innerHTML = '';

        const rows = Array.isArray(data) ? data : [];

        if (rows.length === 0) {
            tableBody.innerHTML = '<tr><td colspan="2" class="text-center">Нет данных</td></tr>';
            if (typeof showAlert === 'function') {
                showAlert('Загружено записей: 0', 'success');
            }
            return;
        }

        rows.forEach((row, idx) => {
            const tr = document.createElement('tr');
            tr.innerHTML = `
                <td>${idx + 1}</td>
                <td>${row.product_code || ''}</td>
            `;
            tableBody.appendChild(tr);
        });

        if (typeof showAlert === 'function') {
            showAlert(`Загружено записей: ${rows.length}`, 'success');
        }
    } catch (error) {
        console.error('Ошибка выполнения Задачи-3:', error);
        tableBody.innerHTML = '<tr><td colspan="2" class="text-center text-danger">Ошибка загрузки</td></tr>';
        if (typeof showAlert === 'function') {
            showAlert('Ошибка выполнения задачи: ' + error.message, 'danger');
        }
    }
}
