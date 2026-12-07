import { z } from "zod";
import { limits } from "@/lib/limits.gen.ts";

const signup = limits.SignupInput;
const login = limits.LoginInput;

const emailShape = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;

export const signupSchema = z.object({
  name: z
    .string()
    .trim()
    .min(signup.name.minLength, "Escribe tu nombre.")
    .max(signup.name.maxLength, `El nombre puede tener hasta ${signup.name.maxLength} caracteres.`),
  email: z
    .string()
    .trim()
    .min(1, "Escribe tu correo.")
    .max(signup.email.maxLength, `El correo puede tener hasta ${signup.email.maxLength} caracteres.`)
    .regex(emailShape, "Escribe un correo válido, como nombre@dominio.com."),
  password: z
    .string()
    .min(signup.password.minLength, `La contraseña necesita al menos ${signup.password.minLength} caracteres.`)
    .max(signup.password.maxLength, `La contraseña puede tener hasta ${signup.password.maxLength} caracteres.`),
});

export const loginSchema = z.object({
  email: z
    .string()
    .trim()
    .min(login.email.minLength, "Escribe tu correo.")
    .max(login.email.maxLength, `El correo puede tener hasta ${login.email.maxLength} caracteres.`),
  password: z
    .string()
    .min(login.password.minLength, "Escribe tu contraseña.")
    .max(login.password.maxLength, `La contraseña puede tener hasta ${login.password.maxLength} caracteres.`),
});

export type SignupValues = z.infer<typeof signupSchema>;
export type LoginValues = z.infer<typeof loginSchema>;

export function nextPath(search: string): string {
  const next = new URLSearchParams(search).get("next");
  return next?.startsWith("/") === true && !next.startsWith("//") ? next : "/";
}
