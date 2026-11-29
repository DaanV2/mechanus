import { parseJson } from './json';

type localStorageKeys =
  'access-token' | 'refresh-token' | 'device-id' | 'device-token' | 'device-refresh-token';

export namespace LocalStorage {
  export function get(key: localStorageKeys): string | null {
    return localStorage.getItem(key);
  }
  export function set(key: localStorageKeys, value: string) {
    return localStorage.setItem(key, value);
  }
  export function remove(key: localStorageKeys) {
    return localStorage.removeItem(key);
  }
  export function getItem<T>(key: localStorageKeys): T | null {
    return parseJson<T>(get(key), `local storage: ${key}`);
  }

  export function setItem<T>(key: localStorageKeys, value: T) {
    return set(key, JSON.stringify(value));
  }
}
