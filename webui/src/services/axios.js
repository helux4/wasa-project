import axios from 'axios';

// __API_URL__ è definito in vite.config.js (come nel template: lo usano per la valutazione).
// Per provare da un altro dispositivo va cambiato lì temporaneamente con l'IP del PC.
const instance = axios.create({
	baseURL: __API_URL__,
	timeout: 1000 * 5
});

// il backend si aspetta l'id utente nell'header Authorization
instance.interceptors.request.use(config => {
	const token = localStorage.getItem('token');
	if (token) {
		config.headers.Authorization = token;
	}
	return config;
});

export default instance;
