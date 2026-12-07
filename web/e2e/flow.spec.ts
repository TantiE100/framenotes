import { expect, test } from "@playwright/test";
import { mocked, open, settle } from "./support.ts";

test("main flow: request, editor, agent change, present and export", async ({ page }) => {
  await page.setViewportSize({ width: 1440, height: 900 });
  await open(page, "/", "empty");
  if (!mocked) {
    await page.getByLabel("Correo").fill(process.env["E2E_EMAIL"] ?? "");
    await page.getByLabel("Contraseña").fill(process.env["E2E_PASSWORD"] ?? "");
    await page.getByRole("button", { name: "Entrar" }).click();
  }
  await settle(page, 800);
  await page.getByLabel("Describe tu presentación").fill("Informe de ventas del trimestre para gerencia");
  await page.getByRole("button", { name: /Crear presentación/ }).click();
  await page.waitForURL(/\/p\/\d+$/);
  await expect(page.getByText(/Armé \d+ diapositivas/)).toBeVisible({ timeout: 120_000 });

  await page.getByLabel("Mensaje para el agente").fill("Que el título sea más corto");
  await page.getByRole("button", { name: "Enviar" }).click();
  await expect(page.getByText(/ajusté la diapositiva|cambié|dejé/i).first()).toBeVisible({ timeout: 120_000 });

  await page.getByRole("button", { name: /Exportar/ }).click();
  await page.getByRole("button", { name: /PDF/ }).click();
  await expect(
    page
      .getByRole("link", { name: /Descargar/ })
      .or(page.getByText(/Listo/))
      .first(),
  ).toBeVisible({
    timeout: 120_000,
  });
  await page.keyboard.press("Escape");

  await page.getByRole("link", { name: "Presentar" }).click();
  await page.waitForURL(/\/present/);
  await expect(page.locator(".slide").first()).toBeVisible();
  await page.keyboard.press("ArrowRight");
  await expect(page.getByText(/^2 \/ \d+$/)).toBeVisible();
});
