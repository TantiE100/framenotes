import { expect, test } from "@playwright/test";
import { Console, createProject, desktop, login, phone, required, shot, uploadVersion, videos } from "./helpers";

const EMAIL = required("E2E_EMAIL");
const PASSWORD = required("E2E_PASSWORD");
const PROCESSING = 240_000;

test("video vertical: la portada y el reproductor respetan 9:16", async ({ browser }) => {
  const media = videos();
  const context = await desktop(browser);
  const editor = await context.newPage();
  const log = new Console("editor", editor);
  await login(editor, EMAIL, PASSWORD);
  await createProject(editor, `Vertical ${Date.now()}`, "Andina Films");
  await uploadVersion(editor, media.vertical);
  await expect(editor.locator("video")).toBeVisible({ timeout: PROCESSING });
  await expect.poll(async () => (await editor.locator("video").boundingBox())?.height ?? 0).toBeGreaterThan(300);
  const box = await editor.locator("video").boundingBox();
  expect(box).not.toBeNull();
  expect((box?.width ?? 0) / (box?.height ?? 1)).toBeCloseTo(9 / 16, 1);
  await shot(editor, "desktop-22-vertical");

  const link = await (async () => {
    await editor.getByRole("button", { name: "Copiar link" }).click();
    return editor.evaluate(() => navigator.clipboard.readText());
  })();

  const phoneContext = await phone(browser);
  const client = await phoneContext.newPage();
  const clientLog = new Console("celular", client);
  await client.goto(link);
  await client.getByLabel("Tu nombre").fill("Lucía Rojas");
  await client.getByRole("button", { name: "Continuar" }).click();
  await expect(client.locator("video")).toBeVisible({ timeout: PROCESSING });
  await shot(client, "mobile-09-vertical");

  await editor.goto("/projects");
  await expect(editor.locator("fn-card img").first()).toBeVisible();
  const cover = await editor
    .locator("fn-card img")
    .first()
    .evaluate((image: HTMLImageElement) => image.naturalHeight > image.naturalWidth);
  expect(cover).toBe(true);

  expect([...log.problems, ...clientLog.problems]).toEqual([]);
  await context.close();
  await phoneContext.close();
});

test("video sin audio: forma de onda plana y sin transcripción", async ({ browser }) => {
  const media = videos();
  const context = await desktop(browser);
  const editor = await context.newPage();
  const log = new Console("editor", editor);
  await login(editor, EMAIL, PASSWORD);
  await createProject(editor, `Sin audio ${Date.now()}`, "Andina Films");
  await uploadVersion(editor, media.silent);
  await expect(editor.locator("video")).toBeVisible({ timeout: PROCESSING });
  await expect(editor.getByRole("button", { name: "Subtítulos" })).toHaveCount(0);
  await editor.getByRole("tab", { name: "Transcripción" }).click();
  await expect(
    editor
      .getByRole("heading", { name: "Esta versión no tiene voz" })
      .or(editor.getByText("Esta versión no tiene voz")),
  ).toBeVisible();
  await shot(editor, "desktop-23-sin-audio");
  expect(log.problems).toEqual([]);
  await context.close();
});

test("video que no se puede procesar: el editor ve el motivo y puede subir otra vez", async ({ browser }) => {
  const context = await desktop(browser);
  const editor = await context.newPage();
  const log = new Console("editor", editor);
  await login(editor, EMAIL, PASSWORD);
  await createProject(editor, `Dañado ${Date.now()}`, "Andina Films");
  await editor.getByRole("button", { name: "Subir versión" }).first().click();
  const dialog = editor.getByRole("dialog", { name: "Subir versión" });
  await dialog.getByLabel("Elegir archivo de video").setInputFiles({
    name: "dañado.mp4",
    mimeType: "video/mp4",
    buffer: Buffer.from("esto no es un video real, solo bytes sin formato"),
  });
  await dialog.getByRole("button", { name: "Subir", exact: true }).click();
  await expect(editor).toHaveURL(/\/v\/1$/);
  await expect(editor.getByRole("heading", { name: "La versión no se pudo procesar" })).toBeVisible({
    timeout: PROCESSING,
  });
  await expect(editor.getByRole("button", { name: "Subir otra vez" })).toBeVisible();
  await shot(editor, "desktop-24-version-fallida");
  expect(log.problems).toEqual([]);
  await context.close();
});
