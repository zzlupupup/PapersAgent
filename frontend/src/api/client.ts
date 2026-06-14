import type { APIResponse } from '../types';

type GetTokenFn = () => string | null;

class ApiClient {
  private baseUrl: string;
  private getToken: GetTokenFn;
  private onUnauthorized: (() => void) | null = null;

  constructor(baseUrl = '', getToken: GetTokenFn = () => null) {
    this.baseUrl = baseUrl;
    this.getToken = getToken;
  }

  setGetToken(fn: GetTokenFn) {
    this.getToken = fn;
  }

  setOnUnauthorized(fn: () => void) {
    this.onUnauthorized = fn;
  }

  private async request<T>(
    method: string,
    path: string,
    body?: unknown,
  ): Promise<T> {
    const headers: Record<string, string> = {
      'Content-Type': 'application/json',
    };

    const token = this.getToken();
    if (token) {
      headers['Authorization'] = `Bearer ${token}`;
    }

    const res = await fetch(`${this.baseUrl}${path}`, {
      method,
      headers,
      body: body ? JSON.stringify(body) : undefined,
    });

    if (res.status === 401 && this.onUnauthorized) {
      this.onUnauthorized();
    }

    const json = (await res.json()) as APIResponse<T>;

    if (!json.success) {
      throw new Error(json.error || 'request failed');
    }

    return json.data as T;
  }

  async get<T>(path: string): Promise<T> {
    return this.request<T>('GET', path);
  }

  async post<T>(path: string, body?: unknown): Promise<T> {
    return this.request<T>('POST', path, body);
  }

  async put<T>(path: string, body?: unknown): Promise<T> {
    return this.request<T>('PUT', path, body);
  }

  async delete<T>(path: string): Promise<T> {
    return this.request<T>('DELETE', path);
  }
}

export const api = new ApiClient();
