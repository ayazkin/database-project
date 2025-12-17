// js/view.js

// Эндпоинт VIEW (относительно API_BASE = '/api' из app.js)
const VIEW_ENDPOINT = '/product-assembly-labor';

// Безопасное экранирование (чтобы не вставлять HTML в таблицу)
function escapeHtml(value) {
    if (value === null || value === undefined) return '';
    return String(value)
        .replace(/&/g, '&amp;')
        .replace(/</g, '&lt;')
        .replace(/>/g, '&gt;')
        .replace(/"/g, '&quot;')
        .replace(/'/g, '&#039;');
}

// На случай, если бэкенд вернёт не "чистый массив"
function normalizeRows(data) {
    if (Array.isArray(data)) return data;
    if (data && Array.isArray(data.rows)) return data.rows;
    if (data && Array.isArray(data.data)) return data.data;
    return [];
}

function setTableMessage(message, isError = false) {
    const tbody = document.getElementById('viewTableBody');
    if (!tbody) return;

    tbody.innerHTML = `
        <tr>
            <td colspan="10" class="text-center ${isError ? 'text-danger' : ''}">
                ${escapeHtml(message)}
            </td>
        </tr>
    `;
}

function renderViewRows(rows) {
    const tbody = document.getElementById('viewTableBody');
    if (!tbody) return;

    if (!rows || rows.length === 0) {
        setTableMessage('Нет данных');
        return;
    }

    tbody.innerHTML = '';

    rows.forEach(r => {
        // Ожидаемые поля:
        // product_code, part_code, part_name, part_type,
        // operation_num, quantity_per_oper,
        // job_code, worker_grade,
        // prep_time_in_mins, piece_time_in_mins

        const tr = document.createElement('tr');
        tr.innerHTML = `
            <td>${escapeHtml(r.product_code)}</td>
            <td>${escapeHtml(r.part_code)}</td>
            <td>${escapeHtml(r.part_name)}</td>
            <td>${escapeHtml(r.part_type)}</td>
            <td>${escapeHtml(r.operation_num)}</td>
            <td>${escapeHtml(r.quantity_per_oper)}</td>
            <td>${escapeHtml(r.job_code)}</td>
            <td>${escapeHtml(r.worker_grade)}</td>
            <td>${escapeHtml(r.prep_time_in_mins)}</td>
            <td>${escapeHtml(r.piece_time_in_mins)}</td>
        `;
        tbody.appendChild(tr);
    });
}

// Загрузить (если введён product_code — берём /.../CODE, иначе /... )
async function loadView() {
    const input = document.getElementById('productCodeFilter');
    const productCode = (input?.value || '').trim();

    setTableMessage('Загрузка данных...');

    try {
        const endpoint = productCode
            ? `${VIEW_ENDPOINT}/${encodeURIComponent(productCode)}`
            : VIEW_ENDPOINT;

        const data = await apiCall(endpoint);
        const rows = normalizeRows(data);

        renderViewRows(rows);
    } catch (error) {
        console.error('Error loading view:', error);
        setTableMessage(`Ошибка загрузки: ${error.message}`, true);
    }
}

// Все данные (сброс фильтра)
async function loadViewAll() {
    const input = document.getElementById('productCodeFilter');
    if (input) input.value = '';
    await loadView();
}

// Enter в поле фильтра = Загрузить
document.addEventListener('DOMContentLoaded', () => {
    const input = document.getElementById('productCodeFilter');
    if (input) {
        input.addEventListener('keydown', (e) => {
            if (e.key === 'Enter') {
                e.preventDefault();
                loadView();
            }
        });
    }
});
