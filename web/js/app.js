// Базовый URL для API
const API_BASE = '/api';

// Утилита для выполнения API запросов
async function apiCall(endpoint, options = {}) {
    const url = `${API_BASE}${endpoint}`;
    const defaultOptions = {
        headers: {
            'Content-Type': 'application/json',
        },
    };
    
    const config = { ...defaultOptions, ...options };
    
    try {
        const response = await fetch(url, config);
        const data = await response.json();
        
        if (!response.ok) {
            throw new Error(data.error || `HTTP error! status: ${response.status}`);
        }
        
        return data;
    } catch (error) {
        console.error('API call error:', error);
        throw error;
    }
}

// Загрузка данных при загрузке страницы
document.addEventListener('DOMContentLoaded', function() {
    loadParts();
    loadLaborCosts();
    loadPartsAssembly();
});

// Загрузка таблицы Parts
async function loadParts() {
    const tbody = document.getElementById('partsTableBody');
    if (!tbody) return;
    
    tbody.innerHTML = '<tr><td colspan="7" class="text-center">Загрузка данных...</td></tr>';
    
    try {
        const data = await apiCall('/parts');
        
        if (data.length === 0) {
            tbody.innerHTML = '<tr><td colspan="7" class="text-center">Нет данных</td></tr>';
            return;
        }
        
        tbody.innerHTML = '';
        data.forEach(part => {
            const row = document.createElement('tr');
            row.innerHTML = `
                <td>${part.part_id}</td>
                <td>${part.part_code}</td>
                <td>${part.part_type}</td>
                <td>${part.part_name}</td>
                <td>${part.unit}</td>
                <td>${part.plan_price.toFixed(2)}</td>
                <td>
                    <button class="btn btn-sm btn-warning" onclick="editPart(${part.part_id})">
                        <i class="bi bi-pencil"></i> Редактировать
                    </button>
                    <button class="btn btn-sm btn-danger" onclick="deletePart(${part.part_id})">
                        <i class="bi bi-trash"></i> Удалить
                    </button>
                </td>
            `;
            tbody.appendChild(row);
        });
    } catch (error) {
        tbody.innerHTML = `<tr><td colspan="7" class="text-center text-danger">Ошибка загрузки: ${error.message}</td></tr>`;
        console.error('Error loading parts:', error);
    }
}

// Загрузка таблицы LaborCosts
async function loadLaborCosts() {
    const tbody = document.getElementById('laborCostsTableBody');
    if (!tbody) return;
    
    tbody.innerHTML = '<tr><td colspan="8" class="text-center">Загрузка данных...</td></tr>';
    
    try {
        const data = await apiCall('/laborcosts');
        
        if (data.length === 0) {
            tbody.innerHTML = '<tr><td colspan="8" class="text-center">Нет данных</td></tr>';
            return;
        }
        
        tbody.innerHTML = '';
        data.forEach(lc => {
            const row = document.createElement('tr');
            row.innerHTML = `
                <td>${lc.product_code}</td>
                <td>${lc.operation_num}</td>
                <td>${lc.job_code}</td>
                <td>${lc.worker_grade}</td>
                <td>${lc.tarrif_code}</td>
                <td>${lc.prep_time_in_mins}</td>
                <td>${lc.piece_time_in_mins}</td>
                <td>
                    <button class="btn btn-sm btn-warning" onclick="editLaborCost('${lc.product_code}', ${lc.operation_num})">
                        <i class="bi bi-pencil"></i> Редактировать
                    </button>
                    <button class="btn btn-sm btn-danger" onclick="deleteLaborCost('${lc.product_code}', ${lc.operation_num})">
                        <i class="bi bi-trash"></i> Удалить
                    </button>
                </td>
            `;
            tbody.appendChild(row);
        });
    } catch (error) {
        tbody.innerHTML = `<tr><td colspan="8" class="text-center text-danger">Ошибка загрузки: ${error.message}</td></tr>`;
        console.error('Error loading labor costs:', error);
    }
}

// Загрузка таблицы PartsAssembly
async function loadPartsAssembly() {
    const tbody = document.getElementById('partsAssemblyTableBody');
    if (!tbody) return;
    
    tbody.innerHTML = '<tr><td colspan="5" class="text-center">Загрузка данных...</td></tr>';
    
    try {
        const data = await apiCall('/partsassembly');
        
        if (data.length === 0) {
            tbody.innerHTML = '<tr><td colspan="5" class="text-center">Нет данных</td></tr>';
            return;
        }
        
        tbody.innerHTML = '';
        data.forEach(pa => {
            const row = document.createElement('tr');
            row.innerHTML = `
                <td>${pa.product_code}</td>
                <td>${pa.part_code}</td>
                <td>${pa.operation_num}</td>
                <td>${pa.quantity_per_oper}</td>
                <td>
                    <button class="btn btn-sm btn-warning" onclick="editPartsAssembly('${pa.product_code}', '${pa.part_code}', ${pa.operation_num})">
                        <i class="bi bi-pencil"></i> Редактировать
                    </button>
                    <button class="btn btn-sm btn-danger" onclick="deletePartsAssembly('${pa.product_code}', '${pa.part_code}', ${pa.operation_num})">
                        <i class="bi bi-trash"></i> Удалить
                    </button>
                </td>
            `;
            tbody.appendChild(row);
        });
    } catch (error) {
        tbody.innerHTML = `<tr><td colspan="5" class="text-center text-danger">Ошибка загрузки: ${error.message}</td></tr>`;
        console.error('Error loading parts assembly:', error);
    }
}

// Вызов хранимой процедуры
async function callStoredProcedure() {
    const productCode = document.getElementById('productCodeInput').value.trim();
    const resultDiv = document.getElementById('procedureResult');
    
    if (!productCode) {
        resultDiv.className = 'alert alert-warning mb-0';
        resultDiv.textContent = 'Введите код изделия';
        return;
    }
    
    resultDiv.className = 'alert alert-info mb-0';
    resultDiv.textContent = 'Вычисление...';
    
    try {
        const data = await apiCall(`/sumprices?product_code=${encodeURIComponent(productCode)}`);
        resultDiv.className = 'alert alert-success mb-0';
        resultDiv.textContent = `Сумма цен: ${data.total.toFixed(2)}`;
    } catch (error) {
        resultDiv.className = 'alert alert-danger mb-0';
        resultDiv.textContent = `Ошибка: ${error.message}`;
        console.error('Error calling stored procedure:', error);
    }
}

// Модальные окна для добавления
function showAddPartModal() {
    document.getElementById('partModalTitle').textContent = 'Добавить деталь';
    document.getElementById('partId').value = '';
    document.getElementById('partForm').reset();
    const modal = new bootstrap.Modal(document.getElementById('partModal'));
    modal.show();
}

function showAddLaborCostModal() {
    document.getElementById('laborCostModalTitle').textContent = 'Добавить норму затрат труда';
    document.getElementById('laborCostProductCode').value = '';
    document.getElementById('laborCostOperationNum').value = '';
    document.getElementById('laborCostForm').reset();
    const modal = new bootstrap.Modal(document.getElementById('laborCostModal'));
    modal.show();
}

function showAddPartsAssemblyModal() {
    document.getElementById('partsAssemblyModalTitle').textContent = 'Добавить сборку';
    document.getElementById('partsAssemblyProductCode').value = '';
    document.getElementById('partsAssemblyPartCode').value = '';
    document.getElementById('partsAssemblyOperationNum').value = '';
    document.getElementById('partsAssemblyForm').reset();
    const modal = new bootstrap.Modal(document.getElementById('partsAssemblyModal'));
    modal.show();
}

// Сохранение Parts
async function savePart() {
    const id = document.getElementById('partId').value;
    const partCode = document.getElementById('partCode').value.trim();
    const partType = document.getElementById('partType').value;
    const partName = document.getElementById('partName').value.trim();
    const unit = document.getElementById('partUnit').value.trim();
    const planPrice = parseFloat(document.getElementById('partPlanPrice').value);
    
    if (!partCode || !partType || !partName || !unit || !planPrice || planPrice <= 0) {
        alert('Заполните все поля корректно');
        return;
    }
    
    const data = {
        part_code: partCode,
        part_type: partType,
        part_name: partName,
        unit: unit,
        plan_price: planPrice
    };
    
    try {
        if (id) {
            // Обновление
            await apiCall(`/parts/${id}`, {
                method: 'PUT',
                body: JSON.stringify(data)
            });
        } else {
            // Создание
            await apiCall('/parts', {
                method: 'POST',
                body: JSON.stringify(data)
            });
        }
        
        bootstrap.Modal.getInstance(document.getElementById('partModal')).hide();
        loadParts();
    } catch (error) {
        alert(`Ошибка: ${error.message}`);
        console.error('Error saving part:', error);
    }
}

// Сохранение LaborCost
async function saveLaborCost() {
    const productCode = document.getElementById('laborCostProductCode').value;
    const operationNum = document.getElementById('laborCostOperationNum').value;
    const productCodeInput = document.getElementById('laborCostProductCodeInput').value.trim();
    const operationNumInput = parseInt(document.getElementById('laborCostOperationNumInput').value);
    const jobCode = parseInt(document.getElementById('laborCostJobCode').value);
    const workerGrade = parseInt(document.getElementById('laborCostWorkerGrade').value);
    const tarrifCode = parseInt(document.getElementById('laborCostTarrifCode').value);
    const prepTime = parseInt(document.getElementById('laborCostPrepTime').value);
    const pieceTime = parseInt(document.getElementById('laborCostPieceTime').value);
    
    if (!productCodeInput || !operationNumInput || !jobCode || !workerGrade || !tarrifCode || !prepTime || !pieceTime) {
        alert('Заполните все поля');
        return;
    }
    
    const data = {
        product_code: productCodeInput,
        operation_num: operationNumInput,
        job_code: jobCode,
        worker_grade: workerGrade,
        tarrif_code: tarrifCode,
        prep_time_in_mins: prepTime,
        piece_time_in_mins: pieceTime
    };
    
    try {
        if (productCode && operationNum) {
            // Обновление
            await apiCall(`/laborcosts/${productCode}/${operationNum}`, {
                method: 'PUT',
                body: JSON.stringify({
                    job_code: jobCode,
                    worker_grade: workerGrade,
                    tarrif_code: tarrifCode,
                    prep_time_in_mins: prepTime,
                    piece_time_in_mins: pieceTime
                })
            });
        } else {
            // Создание
            await apiCall('/laborcosts', {
                method: 'POST',
                body: JSON.stringify(data)
            });
        }
        
        bootstrap.Modal.getInstance(document.getElementById('laborCostModal')).hide();
        loadLaborCosts();
    } catch (error) {
        alert(`Ошибка: ${error.message}`);
        console.error('Error saving labor cost:', error);
    }
}

// Сохранение PartsAssembly
async function savePartsAssembly() {
    const productCode = document.getElementById('partsAssemblyProductCode').value;
    const partCode = document.getElementById('partsAssemblyPartCode').value;
    const operationNum = document.getElementById('partsAssemblyOperationNum').value;
    const productCodeInput = document.getElementById('partsAssemblyProductCodeInput').value.trim();
    const partCodeInput = document.getElementById('partsAssemblyPartCodeInput').value.trim();
    const operationNumInput = parseInt(document.getElementById('partsAssemblyOperationNumInput').value);
    const quantity = parseInt(document.getElementById('partsAssemblyQuantity').value);
    
    if (!productCodeInput || !partCodeInput || !operationNumInput || !quantity) {
        alert('Заполните все поля');
        return;
    }
    
    const data = {
        product_code: productCodeInput,
        part_code: partCodeInput,
        operation_num: operationNumInput,
        quantity_per_oper: quantity
    };
    
    try {
        if (productCode && partCode && operationNum) {
            // Обновление
            await apiCall(`/partsassembly/${productCode}/${partCode}/${operationNum}`, {
                method: 'PUT',
                body: JSON.stringify({
                    quantity_per_oper: quantity
                })
            });
        } else {
            // Создание
            await apiCall('/partsassembly', {
                method: 'POST',
                body: JSON.stringify(data)
            });
        }
        
        bootstrap.Modal.getInstance(document.getElementById('partsAssemblyModal')).hide();
        loadPartsAssembly();
    } catch (error) {
        alert(`Ошибка: ${error.message}`);
        console.error('Error saving parts assembly:', error);
    }
}

// Редактирование Parts
async function editPart(id) {
    try {
        const part = await apiCall(`/parts/${id}`);
        document.getElementById('partModalTitle').textContent = 'Редактировать деталь';
        document.getElementById('partId').value = part.part_id;
        document.getElementById('partCode').value = part.part_code;
        document.getElementById('partType').value = part.part_type;
        document.getElementById('partName').value = part.part_name;
        document.getElementById('partUnit').value = part.unit;
        document.getElementById('partPlanPrice').value = part.plan_price;
        const modal = new bootstrap.Modal(document.getElementById('partModal'));
        modal.show();
    } catch (error) {
        alert(`Ошибка загрузки: ${error.message}`);
        console.error('Error loading part:', error);
    }
}

// Редактирование LaborCost
async function editLaborCost(productCode, operationNum) {
    try {
        const lc = await apiCall(`/laborcosts/${productCode}/${operationNum}`);
        document.getElementById('laborCostModalTitle').textContent = 'Редактировать норму затрат труда';
        document.getElementById('laborCostProductCode').value = lc.product_code;
        document.getElementById('laborCostOperationNum').value = lc.operation_num;
        document.getElementById('laborCostProductCodeInput').value = lc.product_code;
        document.getElementById('laborCostOperationNumInput').value = lc.operation_num;
        document.getElementById('laborCostJobCode').value = lc.job_code;
        document.getElementById('laborCostWorkerGrade').value = lc.worker_grade;
        document.getElementById('laborCostTarrifCode').value = lc.tarrif_code;
        document.getElementById('laborCostPrepTime').value = lc.prep_time_in_mins;
        document.getElementById('laborCostPieceTime').value = lc.piece_time_in_mins;
        const modal = new bootstrap.Modal(document.getElementById('laborCostModal'));
        modal.show();
    } catch (error) {
        alert(`Ошибка загрузки: ${error.message}`);
        console.error('Error loading labor cost:', error);
    }
}

// Редактирование PartsAssembly
async function editPartsAssembly(productCode, partCode, operationNum) {
    try {
        const pa = await apiCall(`/partsassembly/${productCode}/${partCode}/${operationNum}`);
        document.getElementById('partsAssemblyModalTitle').textContent = 'Редактировать сборку';
        document.getElementById('partsAssemblyProductCode').value = pa.product_code;
        document.getElementById('partsAssemblyPartCode').value = pa.part_code;
        document.getElementById('partsAssemblyOperationNum').value = pa.operation_num;
        document.getElementById('partsAssemblyProductCodeInput').value = pa.product_code;
        document.getElementById('partsAssemblyPartCodeInput').value = pa.part_code;
        document.getElementById('partsAssemblyOperationNumInput').value = pa.operation_num;
        document.getElementById('partsAssemblyQuantity').value = pa.quantity_per_oper;
        const modal = new bootstrap.Modal(document.getElementById('partsAssemblyModal'));
        modal.show();
    } catch (error) {
        alert(`Ошибка загрузки: ${error.message}`);
        console.error('Error loading parts assembly:', error);
    }
}

// Удаление Parts
async function deletePart(id) {
    if (!confirm('Вы уверены, что хотите удалить эту деталь?')) {
        return;
    }
    
    try {
        await apiCall(`/parts/${id}`, { method: 'DELETE' });
        loadParts();
    } catch (error) {
        alert(`Ошибка удаления: ${error.message}`);
        console.error('Error deleting part:', error);
    }
}

// Удаление LaborCost
async function deleteLaborCost(productCode, operationNum) {
    if (!confirm('Вы уверены, что хотите удалить эту запись?')) {
        return;
    }
    
    try {
        await apiCall(`/laborcosts/${productCode}/${operationNum}`, { method: 'DELETE' });
        loadLaborCosts();
    } catch (error) {
        alert(`Ошибка удаления: ${error.message}`);
        console.error('Error deleting labor cost:', error);
    }
}

// Удаление PartsAssembly
async function deletePartsAssembly(productCode, partCode, operationNum) {
    if (!confirm('Вы уверены, что хотите удалить эту запись?')) {
        return;
    }
    
    try {
        await apiCall(`/partsassembly/${productCode}/${partCode}/${operationNum}`, { method: 'DELETE' });
        loadPartsAssembly();
    } catch (error) {
        alert(`Ошибка удаления: ${error.message}`);
        console.error('Error deleting parts assembly:', error);
    }
}
