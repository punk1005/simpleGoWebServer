function setUlPages(pagesArr) {
    let u = $('#ul-pages-list');
    u.empty();
    if (pagesArr && pagesArr.length != 0) {
        pagesArr.forEach(l => {
            let li = $('<li>', { text : l });
            u.append(li);
        });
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