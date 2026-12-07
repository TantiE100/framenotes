export type Scope =
  | { readonly kind: "editor"; readonly id: number }
  | { readonly kind: "review"; readonly token: string };

export const API = "/api";

export function projectPath(scope: Scope): string {
  return scope.kind === "editor" ? `${API}/projects/${scope.id}` : `${API}/reviews/${encodeURIComponent(scope.token)}`;
}

export function versionPath(scope: Scope, number: number): string {
  return `${projectPath(scope)}/versions/${number}`;
}

export function appPath(scope: Scope, number?: number): string[] {
  const root = scope.kind === "editor" ? ["/projects", String(scope.id)] : ["/r", scope.token];
  return number === undefined ? root : [...root, "v", String(number)];
}
