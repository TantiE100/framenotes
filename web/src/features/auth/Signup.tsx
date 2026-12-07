import { zodResolver } from "@hookform/resolvers/zod";
import { Controller, useForm } from "react-hook-form";
import { Link, useLocation, useNavigate } from "react-router";
import { Button } from "@/components/Button.tsx";
import { TextField } from "@/components/Field.tsx";
import { AuthFrame } from "@/features/auth/AuthFrame.tsx";
import { useSignup } from "@/features/auth/auth.api.ts";
import { nextPath, type SignupValues, signupSchema } from "@/features/auth/auth.model.ts";
import { ApiError } from "@/lib/errors.ts";
import { limits } from "@/lib/limits.gen.ts";

export function Signup() {
  const navigate = useNavigate();
  const location = useLocation();
  const signup = useSignup();
  const form = useForm<SignupValues>({
    resolver: zodResolver(signupSchema),
    defaultValues: { name: "", email: "", password: "" },
  });
  const { errors } = form.formState;

  const submit = form.handleSubmit(async (values) => {
    try {
      await signup.mutateAsync(values);
      navigate(nextPath(location.search), { replace: true });
    } catch (error) {
      if (
        error instanceof ApiError &&
        (error.field === "name" || error.field === "email" || error.field === "password")
      ) {
        form.setError(error.field, { message: error.message });
      } else {
        form.setError("root", { message: error instanceof Error ? error.message : "" });
      }
    }
  });

  return (
    <AuthFrame
      title="Crea tu cuenta"
      lead="Sube o graba una reunión y recibe sus notas, hablantes y pendientes."
      footer={
        <>
          ¿Ya tienes cuenta? <Link to={`/login${location.search}`}>Entra</Link>
        </>
      }
    >
      <form className="auth-form" onSubmit={submit} noValidate>
        <Controller
          control={form.control}
          name="name"
          render={({ field }) => (
            <TextField
              label="Nombre"
              autoComplete="name"
              name="name"
              value={field.value}
              onValueChange={field.onChange}
              onBlur={field.onBlur}
              error={errors.name?.message}
            />
          )}
        />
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
              autoComplete="new-password"
              name="password"
              value={field.value}
              onValueChange={field.onChange}
              onBlur={field.onBlur}
              hint={`Entre ${limits.SignupInput.password.minLength} y ${limits.SignupInput.password.maxLength} caracteres.`}
              error={errors.password?.message ?? errors.root?.message}
            />
          )}
        />
        <Button type="submit" variant="primary" className="auth-submit" disabled={signup.isPending}>
          {signup.isPending ? "Creando…" : "Crear cuenta"}
        </Button>
      </form>
    </AuthFrame>
  );
}
