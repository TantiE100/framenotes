import { z } from "zod";
import { limits } from "@/lib/limits.gen.ts";

const signup = limits.SignupInput;
const login = limits.LoginInput;

export const signupSchema = z.object({
  name: z
    .string()
    .trim()
    .min(signup.name.minLength, "Escribe tu nombre.")
    .max(signup.name.maxLength, `Usa hasta ${signup.name.maxLength} caracteres.`),
  email: z
    .string()
    .trim()
    .min(signup.email.minLength, "Escribe tu correo.")
    .max(signup.email.maxLength, "El correo es demasiado largo.")
    .regex(/^[^\s@]+@[^\s@]+$/, "Escribe un correo válido."),
  password: z
    .string()
    .min(signup.password.minLength, `Usa al menos ${signup.password.minLength} caracteres.`)
    .refine(
      (value) => new TextEncoder().encode(value).length <= signup.password.maxLength,
      `Usa como máximo ${signup.password.maxLength} bytes.`,
    ),
});

export const loginSchema = z.object({
  email: z
    .string()
    .trim()
    .min(login.email.minLength, "Escribe tu correo.")
    .max(login.email.maxLength, "El correo es demasiado largo."),
  password: z
    .string()
    .min(login.password.minLength, "Escribe tu contraseña.")
    .max(login.password.maxLength, "La contraseña es demasiado larga."),
});

export type SignupValues = z.infer<typeof signupSchema>;
export type LoginValues = z.infer<typeof loginSchema>;

export function nextPath(search: string): string {
  const next = new URLSearchParams(search).get("next");
  return next?.startsWith("/") && !next.startsWith("//") ? next : "/";
}
