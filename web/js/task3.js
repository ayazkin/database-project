async function executeTask3() {
    const tableBody = document.getElementById('task3TableBody');

    tableBody.innerHTML = '<tr><td colspan="2" class="text-center">Загрузка...</td></tr>';

    try {
        const data = await apiCall('/task3');

        tableBody.innerHTML = '';

        // если data === null, то data.length упадёт, поэтому делаем защиту
        const rows = Array.isArray(data) ? data : [];

        if (rows.length === 0) {
            tableBody.innerHTML = '<tr><td colspan="2" class="text-center">Нет данных</td></tr>';
            showAlert(`Загружено записей: 0`, 'success');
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

        showAlert(`Загружено записей: ${rows.length}`, 'success');
    } catch (error) {
        showAlert('Ошибка выполнения задачи: ' + error.message);
        tableBody.innerHTML = '<tr><td colspan="2" class="text-center text-danger">Ошибка загрузки</td></tr>';
    }
}
