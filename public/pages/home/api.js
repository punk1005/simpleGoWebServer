class API {
    static async getPages() {
        let response = await fetch('/api/getPages');

        return await response.json();
    }
}

class Validator {

    #pages = [];

    static setPages(pagesArr) {
        this.#pages  = pagesArr;
    }
    static getPages() {
        return this.#pages;
    }


    static isPageName(pageName) {
        // 1. Базовая проверка типа данных
        if (typeof pageName !== 'string') return false;

        // Приводим к нижнему регистру для стандартизации URL
        const normalizedName = pageName.toLowerCase();

        // 2. Регулярное выражение: 
        // Начинается с латинской буквы, далее латиница, цифры, дефис или подчеркивание.
        // Общая длина строго от 2 до 50 символов.
        const regex = /^[a-z][a-z0-9-_]{1,49}$/;
        if (!regex.test(normalizedName)) return false;

        // 3. Проверка на зарезервированные системные имена
        const reservedNames = ['admin', 'api', 'login', 'logout', 'settings', 'index', 'main', 'auth'];
        if (reservedNames.includes(normalizedName)) return false;

        // 4. Проверка на уникальность (ищем в приватном массиве #pages)
        // Предполагаем, что в #pages хранятся строки или объекты с полем name
        const isDuplicate = this.#pages.some(page => {
            const existingName = typeof page === 'string' ? page : page.name;
            return existingName?.toLowerCase() === normalizedName;
        });

        if (isDuplicate) return false;

        // Если все проверки пройдены
        return true;
    }

}