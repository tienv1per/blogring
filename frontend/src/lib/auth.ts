"use client";

const TOKEN_KEY = "blogring_token";
const ADMIN_KEY = "blogring_admin";

export function getToken(): string | null {
  if (typeof window === "undefined") return null;
  return localStorage.getItem(TOKEN_KEY);
}

export function setToken(token: string): void {
  localStorage.setItem(TOKEN_KEY, token);
}

export function removeToken(): void {
  localStorage.removeItem(TOKEN_KEY);
  localStorage.removeItem(ADMIN_KEY);
}

export function getStoredAdmin(): { id: number; username: string; display_name: string; role: string } | null {
  if (typeof window === "undefined") return null;
  const data = localStorage.getItem(ADMIN_KEY);
  if (!data) return null;
  try {
    return JSON.parse(data);
  } catch {
    return null;
  }
}

export function setStoredAdmin(admin: { id: number; username: string; display_name: string; role: string }): void {
  localStorage.setItem(ADMIN_KEY, JSON.stringify(admin));
}

export function isAuthenticated(): boolean {
  return !!getToken();
}
