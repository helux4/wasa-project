import axios from 'axios';

// il backend gira sulla stessa macchina che serve la pagina, quindi usiamo
// l'host della pagina: così funziona anche da un altro dispositivo in rete
const instance = axios.create({
  baseURL: import.meta.env.VITE_API_URL || `http://${window.location.hostname}:3000`,
});

// il backend si aspetta l'id utente in Authorization
instance.interceptors.request.use(config => {
  const token = localStorage.getItem('token');
  if (token) {
    config.headers.Authorization = token;
  }
  return config;
});

export default instance;