import axios from "axios";

const TOKEN_KEY = "atps_token";

export const api = axios.create({
  baseURL: (import.meta.env.VITE_API_URL || "") + "/api/v1",
  timeout: 15000,
});

export function getToken() {
  return localStorage.getItem(TOKEN_KEY);
}
export function setToken(token) {
  if (token) localStorage.setItem(TOKEN_KEY, token);
  else localStorage.removeItem(TOKEN_KEY);
}

api.interceptors.request.use((config) => {
  const token = getToken();
  if (token) config.headers.Authorization = `Bearer ${token}`;
  return config;
});

// When the token has expired, log out and go back to the login page.
api.interceptors.response.use(
  (res) => res,
  (err) => {
    if (err.response?.status === 401 && getToken() && !err.config.url.includes("/auth/")) {
      setToken(null);
      localStorage.removeItem("atps_user");
      window.location.href = "/login?expired=1";
    }
    return Promise.reject(err);
  }
);

// get/post/put/del return the "data" part of { data, message }.
export async function get(url, params) {
  return (await api.get(url, { params })).data.data;
}
export async function post(url, body) {
  return (await api.post(url, body)).data;
}
export async function put(url, body) {
  return (await api.put(url, body)).data;
}
export async function patch(url, body) {
  return (await api.patch(url, body)).data;
}
export async function del(url) {
  return (await api.delete(url)).data;
}

// A readable message for any failed request.
export function errorText(err) {
  if (err?.response?.data?.error) return capitalize(err.response.data.error);
  if (err?.response) return `Something went wrong (${err.response.status}).`;
  return "Cannot reach the server. Is the Go backend running?";
}

function capitalize(s) {
  return s.charAt(0).toUpperCase() + s.slice(1);
}
