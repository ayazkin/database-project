async function loadTable(tableName) {
    const tableTitle = document.getElementById('tableTitle');
    const tableHead = document.getElementById('dynamicTableHead');
    const tableBody = document.getElementById('dynamicTableBody');
    
    tableBody.innerHTML = '<tr><td colspan="10" class="text-center">Загрузка...</td></tr>';
    
    try {
        let data;
        let headers;
        
        switch(tableName) {
            case 'parts':
                data = await apiCall('/parts');
                headers = ['ID', 'Код детали', 'Тип', 'Наименование', 'Единица измерения', 'Плановая цена'];
                tableTitle.textContent = 'Таблица: Parts (Детали)';
                break;
            case 'laborcosts':
                data = await apiCall('/laborcosts');
                headers = ['Код изделия', 'Номер операции', 'Код работы', 'Разряд рабочего', 'Тарифный код', 
                          'Подготовительное время (мин)', 'Штучное время (мин)'];
                tableTitle.textContent = 'Таблица: LaborCosts (Нормы затрат труда)';
                break;
            case 'partsassembly':
                data = await apiCall('/partsassembly');
                headers = ['Код изделия', 'Код детали', 'Номер операции', 'Количество на операцию'];
                tableTitle.textContent = 'Таблица: PartsAssembly (Пооперационная сборка)';
                break;
            default:
                throw new Error('Неизвестная таблица');
        }
        
        // Создаем заголовки
        tableHead.innerHTML = '<tr>' + headers.map(h => `<th>${h}</th>`).join('') + '</tr>';
        
        // Заполняем данные
        tableBody.innerHTML = '';
        if (data.length === 0) {
            tableBody.innerHTML = `<tr><td colspan="${headers.length}" class="text-center">Нет данных</td></tr>`;
            return;
        }
        
        data.forEach(row => {
            const tr = document.createElement('tr');
            const cells = [];
            
            switch(tableName) {
                case 'parts':
                    cells.push(
                        row.part_id,
                        row.part_code,
                        row.part_type,
                        row.part_name,
                        row.unit,
                        row.plan_price.toFixed(2)
                    );
                    break;
                case 'laborcosts':
                    cells.push(
                        row.product_code,
                        row.operation_num,
                        row.job_code,
                        row.worker_grade,
                        row.tarrif_code,
                        row.prep_time_in_mins,
                        row.piece_time_in_mins
                    );
                    break;
                case 'partsassembly':
                    cells.push(
                        row.product_code,
                        row.part_code,
                        row.operation_num,
                        row.quantity_per_oper
                    );
                    break;
            }
            
            tr.innerHTML = cells.map(cell => `<td>${cell}</td>`).join('');
            tableBody.appendChild(tr);
        });
        
    } catch (error) {
        showAlert('Ошибка загрузки таблицы: ' + error.message);
        tableBody.innerHTML = `<tr><td colspan="10" class="text-center text-danger">Ошибка загрузки</td></tr>`;
    }
}
