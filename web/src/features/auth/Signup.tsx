import { zodResolver } from "@hookform/resolvers/zod";
import { useForm } from "react-hook-form";
import { Link, useLocation, useNavigate } from "react-router";
import { Button } from "@/components/Button.tsx";
import { TextField } from "@/components/Field.tsx";
import { AuthFrame } from "@/features/auth/AuthFrame.tsx";
import { useSignup } from "@/features/auth/auth.api.ts";
import { nextPath, type SignupValues, signupSchema } from "@/features/auth/auth.model.ts";
import { ApiError } from "@/lib/errors.ts";
import { limits } from "@/lib/limits.gen.ts";

export function Signup() {
  const signup = useSignup();
  const navigate = useNavigate();
  const location = useLocation();
  const form = useForm<SignupValues>({
    resolver: zodResolver(signupSchema),
    defaultValues: { name: "", email: "", password: "" },
  });
  const submit = form.handleSubmit(async (values) => {
    try {
      await signup.mutateAsync(values);
      navigate(nextPath(location.search), { replace: true });
    } catch (error) {
      if (error instanceof ApiError) {
        const field =
          error.field === "name" || error.field === "email" || error.field === "password" ? error.field : "root";
        form.setError(field, { message: error.message });
      } else {
        throw error;
      }
    }
  });
  const errors = form.formState.errors;
  return (
    <AuthFrame title="Crea tu cuenta" lead="Pide una presentación y empieza a retocarla en minutos.">
      <form className="auth-fields" onSubmit={submit} noValidate>
        <TextField label="Nombre" autoComplete="name" error={errors.name?.message} {...form.register("name")} />
        <TextField
          label="Correo"
          type="email"
          autoComplete="email"
          error={errors.email?.message}
          {...form.register("email")}
        />
        <TextField
          label="Contraseña"
          type="password"
          autoComplete="new-password"
          hint={`Desde ${limits.SignupInput.password.minLength} caracteres.`}
          error={errors.password?.message}
          {...form.register("password")}
        />
        {errors.root?.message === undefined ? null : (
          <p className="field-error" role="alert">
            {errors.root.message}
          </p>
        )}
        <Button type="submit" variant="primary" disabled={signup.isPending}>
          Crear cuenta
        </Button>
      </form>
      <p className="auth-switch">
        ¿Ya tienes cuenta? <Link to={`/login${location.search}`}>Entra</Link>
      </p>
    </AuthFrame>
  );
}
