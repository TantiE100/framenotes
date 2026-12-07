import { zodResolver } from "@hookform/resolvers/zod";
import { useForm } from "react-hook-form";
import { Link, useLocation, useNavigate } from "react-router";
import { Button } from "@/components/Button.tsx";
import { TextField } from "@/components/Field.tsx";
import { AuthFrame } from "@/features/auth/AuthFrame.tsx";
import { useLogin } from "@/features/auth/auth.api.ts";
import { type LoginValues, loginSchema, nextPath } from "@/features/auth/auth.model.ts";
import { ApiError } from "@/lib/errors.ts";

export function Login() {
  const login = useLogin();
  const navigate = useNavigate();
  const location = useLocation();
  const form = useForm<LoginValues>({ resolver: zodResolver(loginSchema), defaultValues: { email: "", password: "" } });
  const submit = form.handleSubmit(async (values) => {
    try {
      await login.mutateAsync(values);
      navigate(nextPath(location.search), { replace: true });
    } catch (error) {
      if (error instanceof ApiError) {
        form.setError(error.field === "email" || error.field === "password" ? error.field : "root", {
          message: error.message,
        });
      } else {
        throw error;
      }
    }
  });
  return (
    <AuthFrame title="Entra a tus presentaciones" lead="Usa tu correo y tu contraseña.">
      <form className="auth-fields" onSubmit={submit} noValidate>
        <TextField
          label="Correo"
          type="email"
          autoComplete="email"
          error={form.formState.errors.email?.message}
          {...form.register("email")}
        />
        <TextField
          label="Contraseña"
          type="password"
          autoComplete="current-password"
          error={form.formState.errors.password?.message}
          {...form.register("password")}
        />
        {form.formState.errors.root?.message === undefined ? null : (
          <p className="field-error" role="alert">
            {form.formState.errors.root.message}
          </p>
        )}
        <Button type="submit" variant="primary" disabled={login.isPending}>
          Entrar
        </Button>
      </form>
      <p className="auth-switch">
        ¿Aún no tienes cuenta? <Link to={`/signup${location.search}`}>Crea una</Link>
      </p>
    </AuthFrame>
  );
}
