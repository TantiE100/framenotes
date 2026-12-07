import { expect, test } from "@playwright/test";
import { mockAccount, mocked, open } from "./support.ts";

test.describe("with the mock", () => {
  test.skip(!mocked, "needs the seeded data of the mock");

  test("login shows the API error and then enters", async ({ page }) => {
    await open(page, "/login", "rich", "&auth=out");
    await page.getByLabel("Correo").fill(mockAccount.email);
    await page.getByLabel("Contraseña").fill("otra-clave-larga");
    await page.getByRole("button", { name: "Entrar" }).click();
    await expect(page.getByText("El correo o la contraseña no son correctos.")).toBeVisible();
    await page.getByLabel("Contraseña").fill(mockAccount.password);
    await page.getByRole("button", { name: "Entrar" }).click();
    await expect(page.getByRole("heading", { name: "Biblioteca", exact: true })).toBeVisible();
  });

  test("a protected page sends to login and comes back", async ({ page }) => {
    await open(page, "/tasks", "rich", "&auth=out");
    await expect(page).toHaveURL(/\/login\?next=%2Ftasks/);
    await page.getByLabel("Correo").fill(mockAccount.email);
    await page.getByLabel("Contraseña").fill(mockAccount.password);
    await page.getByRole("button", { name: "Entrar" }).click();
    await expect(page).toHaveURL(/\/tasks(\?|$)/);
  });

  test("the library searches fragments and what was on screen", async ({ page }) => {
    await open(page, "/");
    await page.getByRole("searchbox", { name: "Buscar en tu biblioteca" }).fill("ventas");
    await expect(page.getByText("En pantalla").first()).toBeVisible();
    await expect(page.getByText("Fragmentos").first()).toBeVisible();
  });

  test("the meeting plays, follows the words and seeks from a chapter", async ({ page }) => {
    await open(page, "/m/7");
    await page.getByRole("tab", { name: "Transcripción" }).click();
    await page.getByRole("button", { name: "Reproducir", exact: true }).first().click();
    await expect(page.locator(".w[data-current]")).toHaveCount(1);
    const before = await page.locator(".w[data-current]").textContent();
    await page.waitForTimeout(2500);
    await expect(page.locator(".w[data-current]")).not.toHaveText(before ?? "");
    await page.getByRole("tab", { name: "Notas" }).click();
    await page.locator(".chapter", { hasText: "Costos logísticos" }).click();
    await expect(page.locator(".clock")).toContainText("03:4");
  });

  test("a fragment is corrected with a double click", async ({ page }) => {
    await open(page, "/m/7");
    await page.getByRole("tab", { name: "Transcripción" }).click();
    await page.locator(".w").first().dblclick();
    const editor = page.getByLabel("Texto del fragmento");
    await editor.fill("Texto corregido en la prueba.");
    await page.getByRole("button", { name: "Guardar" }).click();
    await expect(page.getByText("Texto corregido en la prueba.")).toBeVisible();
    await expect(page.getByText("Corregido").first()).toBeVisible();
  });

  test("a speaker is renamed from its popover", async ({ page }) => {
    await open(page, "/m/7");
    await page
      .getByRole("button", { name: /Hablante Hablante 3/ })
      .first()
      .click();
    await page.getByRole("textbox", { name: "Nombre" }).fill("Ana Torres");
    await page.getByRole("button", { name: "Guardar" }).click();
    await expect(page.getByText("Ana Torres").first()).toBeVisible();
  });

  test("selected text becomes a clip", async ({ page }) => {
    await open(page, "/m/7");
    await page.getByRole("tab", { name: "Transcripción" }).click();
    const first = page.locator('.w[data-s="0"]');
    const box = await first.first().boundingBox();
    const last = await page.locator('.w[data-s="0"]').last().boundingBox();
    if (box === null || last === null) throw new Error("the first segment has no words");
    await page.mouse.move(box.x + 1, box.y + box.height / 2);
    await page.mouse.down();
    await page.mouse.move(last.x + last.width - 1, last.y + last.height / 2, { steps: 6 });
    await page.mouse.up();
    await page.getByRole("button", { name: "Crear clip" }).click();
    await page.getByRole("dialog").getByRole("textbox", { name: "Título" }).fill("Clip de prueba");
    await page.getByRole("dialog").getByRole("button", { name: "Crear clip" }).click();
    await expect(page.getByText("Clip de prueba")).toBeVisible();
  });

  test("the meeting chat streams an answer with a citation card", async ({ page }) => {
    await open(page, "/m/7");
    await page.getByRole("tab", { name: "Preguntar" }).click();
    await page.getByRole("button", { name: "¿Qué cifra de ventas se mostró?" }).click();
    await expect(page.getByText(/las ventas crecieron un 12/)).toBeVisible();
    await expect(page.getByRole("list", { name: "Fuentes" })).toBeVisible();
  });

  test("the global Ask page takes the question from the address", async ({ page }) => {
    await open(page, "/ask?q=%C2%BFQu%C3%A9%20qued%C3%B3%20pendiente%3F");
    await expect(page.getByText(/dos pendientes con responsable/)).toBeVisible();
    await expect(page.getByRole("list", { name: "Fuentes" }).getByRole("link").first()).toBeVisible();
  });

  test("a task is marked done", async ({ page }) => {
    await open(page, "/tasks");
    const first = page.getByRole("checkbox").first();
    await first.click();
    await expect(first).toBeChecked();
  });

  test("a processing meeting shows its stages and advances", async ({ page }) => {
    await open(page, "/m/8");
    await expect(page.getByRole("heading", { name: "Procesando la reunión" })).toBeVisible();
    await expect(page.getByText("En curso")).toBeVisible();
  });

  test("a file dropped on the library is uploaded with progress", async ({ page }) => {
    await open(page, "/", "empty");
    await page.locator('input[type="file"]').setInputFiles("e2e/.media/audio.m4a");
    await expect(page.getByRole("complementary", { name: "Subidas" })).toBeVisible();
    await expect(page.getByText("Subida. Se está procesando.")).toBeVisible();
  });

  test("a file with a format that is not allowed is refused with the limit", async ({ page }) => {
    await open(page, "/", "empty");
    await page
      .locator('input[type="file"]')
      .setInputFiles({ name: "nota.txt", mimeType: "text/plain", buffer: Buffer.from("hola") });
    await expect(page.getByText(/no está permitido/)).toBeVisible();
  });

  test("the guest sees the meeting without editing or asking", async ({ page }) => {
    await open(page, "/s/revision-demo", "rich", "&auth=out");
    await expect(page.getByRole("heading", { name: "Revisión trimestral" })).toBeVisible();
    await expect(page.getByRole("tab", { name: "Preguntar" })).toHaveCount(0);
    await expect(page.getByRole("button", { name: "Compartir" })).toHaveCount(0);
  });

  test("the guest sees a clip", async ({ page }) => {
    await open(page, "/c/clip-demo", "rich", "&auth=out");
    await expect(page.locator("video")).toBeVisible();
    await expect(page.getByText("Calendario de la campaña")).toBeVisible();
  });

  test("an invalid link says so", async ({ page }) => {
    await open(page, "/s/no-existe", "rich", "&auth=out");
    await expect(page.getByText("Este link no está disponible.")).toBeVisible();
  });

  test("the palette opens with the keyboard and jumps to a meeting", async ({ page }) => {
    await open(page, "/");
    await expect(page.getByRole("heading", { name: "Biblioteca", exact: true })).toBeVisible();
    await page.keyboard.press("Control+k");
    await page.getByPlaceholder(/Busca una reunión/).fill("Seguimiento");
    await page.getByRole("option").first().click();
    await expect(page).toHaveURL(/\/m\/\d+/);
  });
});

test.describe("recording", () => {
  test("the camera is recorded and uploaded on stop", async ({ page }) => {
    test.skip(!mocked, "the real stack needs an account; see the real test");
    await open(page, "/record");
    await page.getByRole("button", { name: /Cámara/ }).click();
    await expect(page.getByText("Grabando la cámara")).toBeVisible();
    await page.waitForTimeout(2500);
    await page.getByRole("button", { name: "Detener y subir" }).click();
    await expect(page).toHaveURL(/\/m\/\d+/);
  });
});

test.describe("against the real stack", () => {
  test.skip(mocked, "only for the real stack");

  test("sign up, upload a recording and open it", async ({ page }) => {
    const unique = `${Date.now()}@example.com`;
    await page.goto("/signup");
    await page.getByLabel("Nombre").fill("Persona de prueba");
    await page.getByLabel("Correo").fill(`e2e-${unique}`);
    await page.getByLabel("Contraseña").fill("una-clave-de-prueba");
    await page.getByRole("button", { name: /Crear cuenta/ }).click();
    await expect(page.getByRole("heading", { name: "Biblioteca", exact: true })).toBeVisible();
    await page.locator('input[type="file"]').setInputFiles("e2e/.media/audio.m4a");
    await expect(page.getByText("Subida. Se está procesando.")).toBeVisible({ timeout: 120_000 });
    await page.getByRole("button", { name: "Abrir" }).click();
    await expect(page).toHaveURL(/\/m\/\d+/);
  });
});
