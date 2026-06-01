
	async function init() {
		console.log('init start...');
		
		// YOUR INIT CODE HERE

		console.log('init end...');
	}

	// Запускаем через jQuery ready, чтобы DOM точно был готов
	$(document).ready(() => {
		init();
	});
	