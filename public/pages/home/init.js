async function init() {
    console.log('init start...');

    // 1. Получаем данные
    let pages = await API.getPages();
    console.log(pages);

    // 2. Находим контейнер (используем jQuery)
    const $container = $('#pages-list');
    $container.empty(); // очищаем на всякий случай

    // 3. Формируем список
    if (pages && pages.length > 0) {
        pages.forEach(page => {
            // Создаем карточку в современном стиле
            let card = `
                <div class="col-12 col-sm-6 col-md-4 col-lg-3">
                    <div class="card h-100 shadow-sm page-card rounded-3">
                        <div class="card-body p-4 d-flex flex-column justify-content-between">
                            <div class="mb-3">
                                <div class="fs-2 mb-2">📄</div>
                                <h5 class="card-title fw-bold text-dark text-truncate" title="${page}">${page}</h5>
                            </div>
                            <a href="/${page}/" class="btn btn-primary w-100 rounded-pill fw-medium py-2 mt-2">
                                Открыть страницу
                            </a>
                        </div>
                    </div>
                </div>`;
            
            $container.append(card);
        });
    } else {
        // Красивое состояние пустого списка
        let emptyState = `
            <div class="col-12 text-center py-5">
                <div class="fs-1 mb-3 text-muted">📁</div>
                <h4 class="text-secondary fw-semibold">Пока нет созданных страниц</h4>
                <p class="text-muted mb-4">Перейдите в панель управления, чтобы создать свою первую страницу.</p>
                <a href="/admin/" class="btn btn-outline-primary rounded-pill px-4">Создать страницу</a>
            </div>`;
        $container.append(emptyState);
    }

    console.log('init end...');
}

// Запускаем через jQuery ready, чтобы DOM точно был готов
$(document).ready(() => {
    init();
});