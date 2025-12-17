async function executeTask2() {
    const tableBody = document.getElementById('task2TableBody');
    
    tableBody.innerHTML = '<tr><td colspan="6" class="text-center">Загрузка...</td></tr>';
    
    try {
        const data = await apiCall('/task2');
        
        tableBody.innerHTML = '';
        if (data.length === 0) {
            tableBody.innerHTML = '<tr><td colspan="6" class="text-center">Нет данных</td></tr>';
            return;
        }
        
        data.forEach(row => {
            const tr = document.createElement('tr');
            tr.innerHTML = `
                <td>${row.product_code || ''}</td>
                <td>${row.operation_num || ''}</td>
                <td>${row.prep_time_in_min ? row.prep_time_in_min.toFixed(2) : ''}</td>
                <td>${row.piece_time_in_min ? row.piece_time_in_min.toFixed(2) : ''}</td>
                <td>${row.time_share ? (row.time_share * 100).toFixed(2) + '%' : ''}</td>
                <td>${row.max_piece_time ? row.max_piece_time.toFixed(2) : ''}</td>
            `;
            tableBody.appendChild(tr);
        });
        
        showAlert(`Загружено записей: ${data.length}`, 'success');
    } catch (error) {
        showAlert('Ошибка выполнения задачи: ' + error.message);
        tableBody.innerHTML = '<tr><td colspan="6" class="text-center text-danger">Ошибка загрузки</td></tr>';
    }
}
