import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";
import { Login } from "@/features/auth/Login.tsx";
import { renderRoute } from "@/test/render.tsx";

describe("Login", () => {
  it("shows the API error as it comes when the credentials are wrong", async () => {
    renderRoute(<Login />, "/login");
    await userEvent.type(screen.getByLabelText("Correo"), "alguien@example.com");
    await userEvent.type(screen.getByLabelText("Contraseña"), "otra-clave-larga");
    await userEvent.click(screen.getByRole("button", { name: /entrar/i }));
    expect(await screen.findByText("El correo o la contraseña no son correctos.")).toBeInTheDocument();
  });

  it("validates with the contract limits before calling the API", async () => {
    renderRoute(<Login />, "/login");
    await userEvent.click(screen.getByRole("button", { name: /entrar/i }));
    await waitFor(() => expect(document.querySelectorAll(".field-error").length).toBe(2));
  });
});
