export interface LoginDraft {
  readonly email: string;
  readonly password: string;
}

export interface LoginErrors {
  email?: string;
  password?: string;
}

export const EMAIL_REQUIRED = "Escribe tu correo.";
export const PASSWORD_REQUIRED = "Escribe tu contraseña.";

export function validateLogin(draft: LoginDraft): LoginErrors {
  const errors: LoginErrors = {};
  if (draft.email.trim() === "") {
    errors.email = EMAIL_REQUIRED;
  }
  if (draft.password === "") {
    errors.password = PASSWORD_REQUIRED;
  }
  return errors;
}

export function safeNext(next: string | undefined): string {
  if (next === undefined || !next.startsWith("/") || next.startsWith("//") || next.startsWith("/login")) {
    return "/projects";
  }
  return next;
}
