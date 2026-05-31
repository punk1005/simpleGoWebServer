async function init() {
    console.log('init start...');

    // 1. Получаем данные
    let pages = await API.getPages();
    console.log(pages);

    if (pages) {
        Validator.setPages(pages);
    }

    setUlPages(pages);

    

    console.log('init end...');
}

// Запускаем через jQuery ready, чтобы DOM точно был готов
$(document).ready(() => {
    init();
});