// Установка сегодняшней даты по умолчанию
document.addEventListener('DOMContentLoaded', function() {
    const today = new Date().toISOString().split('T')[0];
    document.getElementById('date').value = today;

    // Загрузка записей при старте
    loadItems();
});

// Добавление новой записи
document.getElementById('itemForm').addEventListener('submit', async function(e) {
    e.preventDefault();

    const formData = {
        amount: parseFloat(document.getElementById('amount').value),
        date: document.getElementById('date').value,
        category: document.getElementById('category').value,
        description: document.getElementById('description').value
    };

    try {
        const response = await fetch('/items', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify(formData)
        });

        const result = await response.json();

        if (result.status === 'OK') {
            showMessage('Запись успешно добавлена!', 'success');
            document.getElementById('itemForm').reset();
            document.getElementById('date').value = new Date().toISOString().split('T')[0];
            loadItems();
        } else {
            showMessage('Ошибка: ' + result.error, 'error');
        }
    } catch (error) {
        showMessage('Ошибка при добавлении записи: ' + error.message, 'error');
    }
});

// Загрузка всех записей
async function loadItems(filters = {}) {
    try {
        // Формируем query string
        const params = new URLSearchParams();

        if (filters.category) params.append('category', filters.category);
        if (filters.from_date) params.append('from_date', filters.from_date);
        if (filters.to_date) params.append('to_date', filters.to_date);

        const queryString = params.toString();
        const url = queryString ? `/items?${queryString}` : '/items';

        const response = await fetch(url, {
            method: 'GET',
            headers: {
                'Content-Type': 'application/json'
            }
        });

        const result = await response.json();

        if (result.status === 'OK') {
            displayItems(result.items);
        } else {
            showMessage('Ошибка загрузки записей: ' + result.error, 'error');
        }
    } catch (error) {
        showMessage('Ошибка при загрузке записей: ' + error.message, 'error');
    }
}

// Отображение записей в таблице
function displayItems(items) {
    const tbody = document.getElementById('itemsTableBody');
    tbody.innerHTML = '';

    if (items.length === 0) {
        tbody.innerHTML = '<tr><td colspan="5">Записи не найдены</td></tr>';
        return;
    }

    items.forEach(item => {
        const row = document.createElement('tr');
        row.innerHTML = `
            <td>${item.id}</td>
            <td>${item.amount.toFixed(2)}</td>
            <td>${formatDate(item.date)}</td>
            <td>${item.category}</td>
            <td>${item.description || ''}</td>
        `;
        tbody.appendChild(row);
    });
}

// Применение фильтров
document.getElementById('filterButton').addEventListener('click', function() {
    const filters = {};

    const category = document.getElementById('filterCategory').value;
    const fromDate = document.getElementById('filterFromDate').value;
    const toDate = document.getElementById('filterToDate').value;

    if (category) filters.category = category;
    if (fromDate) filters.from_date = fromDate;
    if (toDate) filters.to_date = toDate;

    loadItems(filters);
});

// Сброс фильтров
document.getElementById('resetButton').addEventListener('click', function() {
    document.getElementById('filterCategory').value = '';
    document.getElementById('filterFromDate').value = '';
    document.getElementById('filterToDate').value = '';
    loadItems();
});

// Получение аналитики
document.getElementById('getAnalytics').addEventListener('click', async function() {
    const fromDate = document.getElementById('analyticsFromDate').value;
    const toDate = document.getElementById('analyticsToDate').value;

    if (!fromDate || !toDate) {
        showMessage('Пожалуйста, заполните обе даты', 'error');
        return;
    }

    try {
        const response = await fetch(`/analytics?from=${fromDate}&to=${toDate}`);
        const result = await response.json();

        if (result.status === 'OK') {
            displayAnalytics(result.data);
        } else {
            showMessage('Ошибка получения аналитики: ' + result.error, 'error');
        }
    } catch (error) {
        showMessage('Ошибка при получении аналитики: ' + error.message, 'error');
    }
});

// Отображение аналитики
function displayAnalytics(data) {
    const resultsDiv = document.getElementById('analyticsResults');
    resultsDiv.innerHTML = `
        <div class="metric-card">
            <div>Общая сумма:</div>
            <div class="metric-value">${data.sum.toFixed(2)}</div>
        </div>
        <div class="metric-card">
            <div>Среднее значение:</div>
            <div class="metric-value">${data.avg.toFixed(2)}</div>
        </div>
        <div class="metric-card">
            <div>Количество записей:</div>
            <div class="metric-value">${data.count}</div>
        </div>
        <div class="metric-card">
            <div>Медиана:</div>
            <div class="metric-value">${data.median.toFixed(2)}</div>
        </div>
        <div class="metric-card">
            <div>90-й перцентиль:</div>
            <div class="metric-value">${data.percentile_90.toFixed(2)}</div>
        </div>
    `;
}

// Вспомогательные функции
function formatDate(dateString) {
    const date = new Date(dateString);
    return date.toLocaleDateString('ru-RU');
}

function showMessage(message, type) {
    // Удаление предыдущих сообщений
    const existingMessages = document.querySelectorAll('.error, .success');
    existingMessages.forEach(msg => msg.remove());

    const messageDiv = document.createElement('div');
    messageDiv.className = type;
    messageDiv.textContent = message;

    document.querySelector('main').prepend(messageDiv);

    // Автоматическое удаление сообщения через 5 секунд
    setTimeout(() => {
        if (messageDiv.parentNode) {
            messageDiv.remove();
        }
    }, 5000);
}

// Установка значений по умолчанию для аналитики (последний месяц)
const today = new Date();
const lastMonth = new Date();
lastMonth.setMonth(lastMonth.getMonth() - 1);

document.getElementById('analyticsFromDate').value = lastMonth.toISOString().split('T')[0];
document.getElementById('analyticsToDate').value = today.toISOString().split('T')[0];