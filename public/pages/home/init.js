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
            // Создаем карточку в стиле Bootstrap
            let card = `
                <div class="col-md-4 mb-3">
                    <div class="card shadow-sm">
                        <div class="card-body">
                            <h5 class="card-title">${page}</h5>
                            <a href="/${page}/" class="btn btn-sm btn-primary">Открыть</a>
                        </div>
                    </div>
                </div>`;
            
            $container.append(card);
        });
    } else {
        $container.append('<p class="text-center">Страницы не найдены</p>');
    }

    console.log('init end...');
}

// Запускаем через jQuery ready, чтобы DOM точно был готов
$(document).ready(() => {
    init();
});