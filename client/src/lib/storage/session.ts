import { parseJson } from './json';

type sessionStorageKeys = 'access-token' | 'refresh-token';

export namespace SessionStorage {
  export function get(key: sessionStorageKeys): string | null {
    return sessionStorage.getItem(key);
  }
  export function set(key: sessionStorageKeys, value: string) {
    return sessionStorage.setItem(key, value);
  }
  export function remove(key: sessionStorageKeys) {
    return sessionStorage.removeItem(key);
  }
  export function getItem<T>(key: sessionStorageKeys): T | null {
    return parseJson<T>(get(key), `session storage: ${key}`);
  }

  export function setItem<T>(key: sessionStorageKeys, value: T) {
    return set(key, JSON.stringify(value));
  }
}
