async function executeTask1() {
    const productCode = document.getElementById('task1ProductCode').value.trim();
    const method = document.getElementById('task1Method').value;
    const tableBody = document.getElementById('task1TableBody');
    
    if (!productCode) {
        showAlert('Введите код изделия');
        return;
    }
    
    tableBody.innerHTML = '<tr><td colspan="4" class="text-center">Загрузка...</td></tr>';
    
    try {
        const endpoint = method === 'sql' ? 'sql' : 'orm';
        const data = await apiCall(`/task1/${endpoint}/${encodeURIComponent(productCode)}`);
        
        tableBody.innerHTML = '';
        if (data.length === 0) {
            tableBody.innerHTML = '<tr><td colspan="4" class="text-center">Нет данных для данного изделия</td></tr>';
            return;
        }
        
        data.forEach(row => {
            const tr = document.createElement('tr');
            tr.innerHTML = `
                <td>${row.part_name || ''}</td>
                <td>${row.operation_num || ''}</td>
                <td>${row.part_type || ''}</td>
                <td>${row.quantity_per_oper || ''}</td>
            `;
            tableBody.appendChild(tr);
        });
        
        showAlert(`Найдено записей: ${data.length} (метод: ${method.toUpperCase()})`, 'success');
    } catch (error) {
        showAlert('Ошибка выполнения задачи: ' + error.message);
        tableBody.innerHTML = '<tr><td colspan="4" class="text-center text-danger">Ошибка загрузки</td></tr>';
    }
}
