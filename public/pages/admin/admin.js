function setUlPages(pagesArr) {
    let u = $('#ul-pages-list');
    u.empty();
    
    // Проверяем, есть ли страницы в массиве
    if (pagesArr && pagesArr.length !== 0) {
        pagesArr.forEach(page => {
            // Формируем красивый URL для перехода (например, /home/ или /about/)
            let pageUrl = '/' + page + '/';

            // Создаем элемент списка со стилями Bootstrap 5
            let li = $('<li>', {
                class: 'list-group-item d-flex justify-content-between align-items-center py-3'
            });

            // Левая часть: иконка папки и название страницы
            let titleWrapper = $('<div>', { class: 'd-flex align-items-center' });
            let icon = $('<span>', { class: 'me-3 fs-5', text: '📄' }); // Можно заменить на иконку из Bootstrap Icons, если подключите
            let name = $('<span>', { class: 'fw-semibold text-dark', text: page });
            
            titleWrapper.append(icon).append(name);

            // Правая часть: кнопка для перехода на саму страницу
            let actionWrapper = $('<div>');
            let viewBtn = $('<a>', {
                href: pageUrl,
                target: '_blank', // Откроет страницу в новой вкладке, чтобы админка не закрывалась
                class: 'btn btn-outline-primary btn-sm rounded-pill px-3 fw-medium',
                text: 'Открыть'
            });

            actionWrapper.append(viewBtn);

            // Собираем всё вместе
            li.append(titleWrapper).append(actionWrapper);
            u.append(li);
        });
    } else {
        // Если список страниц пуст, показываем красивое уведомление
        let emptyLi = $('<li>', {
            class: 'list-group-item text-center text-muted py-4 small',
            text: 'Список страниц пуст. Создайте свою первую страницу слева!'
        });
        u.append(emptyLi);
    }
}


async function createNewPage() {
    // inpet value
    let name = $('#input-page-name').val();
    
    console.log(name);

    if (!Validator.isPageName(name)) {
        alert('Ошибка в имени, задай новое!');
        return;
    }

    let responseResult = await API.createNewPage(name);
    if (responseResult.status)
    
    console.log(responseResult);


}

async function reloadAdminpage() {

}