import { expect, test } from "@playwright/test";
import { gaps, mocked, open, resize, settle, shot } from "./support.ts";

test.skip(!mocked, "the capture matrix runs against the mock");

const sizes = ["phone", "desktop", "wide"] as const;

test.describe("auth", () => {
  for (const size of sizes) {
    test(`login and signup at ${size}`, async ({ page }) => {
      await resize(page, size);
      await open(page, "/login", "rich", "&auth=out");
      await settle(page, 5200);
      await shot(page, `login-${size}`);
      expect(await gaps(page)).toEqual([]);
      await open(page, "/signup", "rich", "&auth=out");
      await settle(page, 1200);
      await shot(page, `signup-${size}`);
      expect(await gaps(page)).toEqual([]);
    });
  }
});

test.describe("home", () => {
  for (const size of sizes) {
    for (const scenario of ["rich", "sparse", "empty"] as const) {
      test(`home ${scenario} at ${size}`, async ({ page }) => {
        await resize(page, size);
        await open(page, "/", scenario);
        await settle(page, 1800);
        await shot(page, `home-${scenario}-${size}`, true);
        expect(await gaps(page)).toEqual([]);
      });
    }
    test(`home loading and error at ${size}`, async ({ page }) => {
      await resize(page, size);
      await open(page, "/", "rich", "&delay=4000");
      await page.waitForTimeout(900);
      await shot(page, `home-loading-${size}`, true);
      await open(page, "/", "rich", "&fail=presentations");
      await settle(page, 1200);
      await shot(page, `home-error-${size}`, true);
    });
  }
});

test.describe("editor", () => {
  for (const [size, width, height] of [
    ["phone", 375, 812],
    ["laptop", 1280, 800],
    ["desktop", 1440, 900],
    ["wide", 2560, 1440],
  ] as const) {
    test(`editor rich at ${size}`, async ({ page }) => {
      await page.setViewportSize({ width, height });
      await open(page, "/p/1");
      await settle(page, 1800);
      await shot(page, `editor-rich-${size}`, size === "phone");
      expect(await gaps(page)).toEqual([]);
    });
    test(`editor sparse and empty panels at ${size}`, async ({ page }) => {
      await page.setViewportSize({ width, height });
      await open(page, "/p/5", "sparse");
      await settle(page, 1500);
      await shot(page, `editor-sparse-${size}`, size === "phone");
      await page.getByRole("tab", { name: "Fuentes" }).click();
      await page.waitForTimeout(500);
      await shot(page, `editor-sources-empty-${size}`, size === "phone");
      await page.getByRole("tab", { name: "Datos" }).click();
      await page.waitForTimeout(500);
      await shot(page, `editor-data-empty-${size}`, size === "phone");
    });
  }

  test("editor panels with data and element selection at desktop", async ({ page }) => {
    await page.setViewportSize({ width: 1440, height: 900 });
    await open(page, "/p/1");
    await settle(page, 1500);
    await page.getByRole("tab", { name: "Fuentes" }).click();
    await page.waitForTimeout(500);
    await shot(page, "editor-sources-desktop");
    await page.getByRole("tab", { name: "Datos" }).click();
    await page.waitForTimeout(500);
    await shot(page, "editor-data-desktop");
    await page.getByRole("tab", { name: "Agente" }).click();
    await page.getByRole("button", { name: "Diapositiva 4", exact: true }).click();
    await page.waitForTimeout(800);
    await page.locator(".stage .el[data-kind='chart']").first().click();
    await page.waitForTimeout(400);
    await shot(page, "editor-chart-selected-desktop");
    await page.getByRole("button", { name: "Historial" }).click();
    await page.waitForTimeout(700);
    await shot(page, "editor-history-desktop");
    await page.keyboard.press("Escape");
    await page.waitForTimeout(700);
    await page.getByRole("button", { name: /Exportar/ }).click();
    await page.getByRole("button", { name: /PDF/ }).click();
    await page.waitForTimeout(1200);
    await shot(page, "editor-export-working-desktop");
    await page.waitForTimeout(2200);
    await shot(page, "editor-export-ready-desktop");
  });

  test("inline editing saves and can be undone", async ({ page }) => {
    await page.setViewportSize({ width: 1440, height: 900 });
    await open(page, "/p/1");
    await settle(page, 1200);
    await page.getByRole("button", { name: "Diapositiva 3", exact: true }).click();
    const title = page.locator(".stage .el[data-slot='title']").first();
    await title.dblclick();
    await page.keyboard.press("ControlOrMeta+A");
    await page.keyboard.type("Título editado en la prueba");
    await page.keyboard.press("Enter");
    await expect(page.locator(".stage .el[data-slot='title']").first()).toContainText("Título editado en la prueba");
    await page.locator("button[aria-label='Deshacer']").click();
    await expect(page.locator(".stage .el[data-slot='title']").first()).not.toContainText(
      "Título editado en la prueba",
    );
    await shot(page, "editor-edit-undo-desktop");
  });

  test("generation builds slides live, with failure and retry", async ({ page }) => {
    await page.setViewportSize({ width: 1440, height: 900 });
    await open(page, "/", "empty");
    await settle(page, 800);
    await page.getByLabel("Describe tu presentación").fill("Informe de ventas del trimestre para gerencia");
    await page.getByRole("button", { name: /Crear presentación/ }).click();
    await page.waitForURL(/\/p\/\d+$/);
    await page.waitForTimeout(2600);
    await shot(page, "editor-generating-desktop");
    await expect(page.getByText(/Armé 7 diapositivas/)).toBeVisible({ timeout: 30_000 });
    await shot(page, "editor-generated-desktop");
    await page.getByLabel("Mensaje para el agente").fill("Que el título sea más corto");
    await page.getByRole("button", { name: "Enviar" }).click();
    await page.waitForTimeout(2200);
    await shot(page, "editor-chat-running-desktop");
    await expect(page.getByText(/ajusté la diapositiva/)).toBeVisible({ timeout: 20_000 });
    await shot(page, "editor-chat-done-desktop");
    await page.getByLabel("Mensaje para el agente").fill("Elimina las tres primeras");
    await page.getByRole("button", { name: "Enviar" }).click();
    await expect(page.getByRole("button", { name: "Confirmar cambios" })).toBeVisible({ timeout: 20_000 });
    await shot(page, "editor-confirmation-desktop");
  });

  test("generation failure offers a retry", async ({ page }) => {
    await page.setViewportSize({ width: 1440, height: 900 });
    await open(page, "/", "empty");
    await page.getByLabel("Describe tu presentación").fill("Una presentación que falla");
    await page.getByRole("button", { name: /Crear presentación/ }).click();
    await page.waitForURL(/\/p\/\d+$/);
    await expect(page.getByRole("button", { name: "Reintentar" })).toBeVisible({ timeout: 30_000 });
    await shot(page, "editor-failed-desktop");
  });
});

test.describe("other screens", () => {
  for (const size of sizes) {
    test(`templates, preferences, present and shared at ${size}`, async ({ page }) => {
      await resize(page, size);
      await open(page, "/templates");
      await settle(page, 1500);
      await shot(page, `templates-${size}`, true);
      await open(page, "/preferences");
      await settle(page, 1200);
      await shot(page, `preferences-${size}`, true);
      await open(page, "/preferences", "empty");
      await settle(page, 1000);
      await shot(page, `preferences-empty-${size}`, true);
      await open(page, "/p/4/present");
      await settle(page, 1500);
      await page.keyboard.press("ArrowRight");
      await page.keyboard.press("ArrowRight");
      await page.keyboard.press("ArrowRight");
      await page.waitForTimeout(900);
      await shot(page, `present-${size}`);
      await page.keyboard.press("p");
      await page.waitForTimeout(500);
      await shot(page, `present-notes-${size}`);
      await open(page, "/s/revision-demo", "rich", "&auth=out");
      await settle(page, 1500);
      await shot(page, `shared-${size}`);
      await open(page, "/s/caducado", "rich", "&auth=out");
      await settle(page, 800);
      await shot(page, `shared-invalid-${size}`);
    });
  }

  test("template detail and import", async ({ page }) => {
    await resize(page, "desktop");
    await open(page, "/templates");
    await settle(page, 1200);
    await page.getByRole("button", { name: "Ver Instituto Ejemplo" }).click();
    await page.waitForTimeout(800);
    await shot(page, "templates-detail-desktop");
    await page.keyboard.press("Escape");
    await page.getByRole("button", { name: /Importar PowerPoint/ }).click();
    await page.waitForTimeout(500);
    await shot(page, "templates-import-desktop");
  });
});
