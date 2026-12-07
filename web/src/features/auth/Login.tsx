import { zodResolver } from "@hookform/resolvers/zod";
import { Controller, useForm } from "react-hook-form";
import { Link, useLocation, useNavigate } from "react-router";
import { Button } from "@/components/Button.tsx";
import { TextField } from "@/components/Field.tsx";
import { AuthFrame } from "@/features/auth/AuthFrame.tsx";
import { useLogin } from "@/features/auth/auth.api.ts";
import { type LoginValues, loginSchema, nextPath } from "@/features/auth/auth.model.ts";
import { ApiError } from "@/lib/errors.ts";

export function Login() {
  const navigate = useNavigate();
  const location = useLocation();
  const login = useLogin();
  const form = useForm<LoginValues>({
    resolver: zodResolver(loginSchema),
    defaultValues: { email: "", password: "" },
  });
  const { errors } = form.formState;

  const submit = form.handleSubmit(async (values) => {
    try {
      await login.mutateAsync(values);
      navigate(nextPath(location.search), { replace: true });
    } catch (error) {
      if (error instanceof ApiError && (error.field === "email" || error.field === "password")) {
        form.setError(error.field, { message: error.message });
      } else {
        form.setError("root", { message: error instanceof Error ? error.message : "" });
      }
    }
  });

  return (
    <AuthFrame
      title="Entra a tu biblioteca"
      lead="Tus reuniones, con sus notas, siguen donde las dejaste."
      footer={
        <>
          ¿Todavía no tienes cuenta? <Link to={`/signup${location.search}`}>Crea una</Link>
        </>
      }
    >
      <form className="auth-form" onSubmit={submit} noValidate>
        <Controller
          control={form.control}
          name="email"
          render={({ field }) => (
            <TextField
              label="Correo"
              type="email"
              autoComplete="email"
              name="email"
              value={field.value}
              onValueChange={field.onChange}
              onBlur={field.onBlur}
              error={errors.email?.message}
            />
          )}
        />
        <Controller
          control={form.control}
          name="password"
          render={({ field }) => (
            <TextField
              label="Contraseña"
              type="password"
              autoComplete="current-password"
              name="password"
              value={field.value}
              onValueChange={field.onChange}
              onBlur={field.onBlur}
              error={errors.password?.message ?? errors.root?.message}
            />
          )}
        />
        <Button type="submit" variant="primary" className="auth-submit" disabled={login.isPending}>
          {login.isPending ? "Entrando…" : "Entrar"}
        </Button>
      </form>
    </AuthFrame>
  );
}
