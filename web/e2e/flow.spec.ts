import { expect, type Locator, type Page, test } from "@playwright/test";
import { Console, desktop, login, phone, required, shot, text, timecode, touchStroke, videos } from "./helpers";

const EMAIL = required("E2E_EMAIL");
const PASSWORD = required("E2E_PASSWORD");
const CLIENT = "Lucía Rojas";
const PROCESSING = 240_000;
const AI = 240_000;

async function box(locator: Locator) {
  await locator.scrollIntoViewIfNeeded();
  const area = await locator.boundingBox();
  if (area === null) {
    throw new Error("the element has no box");
  }
  return area;
}

function inside(area: { x: number; y: number; width: number; height: number }, fx: number, fy: number) {
  return { x: area.x + area.width * fx, y: area.y + area.height * fy };
}

async function seekTimeline(page: Page, fraction: number): Promise<void> {
  const timeline = page.getByRole("slider", { name: "Línea de tiempo" });
  const area = await box(timeline);
  await timeline.tap({ position: { x: area.width * fraction, y: area.height / 2 } });
}

async function clickTimeline(page: Page, fraction: number): Promise<void> {
  const timeline = page.getByRole("slider", { name: "Línea de tiempo" });
  const area = await box(timeline);
  await timeline.click({ position: { x: area.width * fraction, y: area.height / 3 } });
}

test("flujo principal de punta a punta", async ({ browser }) => {
  const media = videos();
  const stamp = Date.now();
  const projectName = `Spot de verano ${stamp}`;
  const watchers: Console[] = [];

  const editorContext = await desktop(browser);
  const editor = await editorContext.newPage();
  const editorLog = new Console("editor", editor);
  watchers.push(editorLog);

  await test.step("acceso del editor", async () => {
    await editor.goto("/projects");
    await expect(editor).toHaveURL(/\/login\?next=%2Fprojects$/);
    await shot(editor, "desktop-01-acceso");

    await editorLog.tolerating(async () => {
      await editor.getByRole("button", { name: "Entrar" }).click();
      await expect(editor.getByText("Escribe tu correo.")).toBeVisible();
      await expect(editor.getByText("Escribe tu contraseña.")).toBeVisible();
      await shot(editor, "desktop-02-acceso-errores");

      await editor.getByLabel("Correo").fill(EMAIL);
      await editor.getByLabel("Contraseña", { exact: true }).fill("incorrecta");
      await editor.getByRole("button", { name: "Entrar" }).click();
      await expect(editor.getByText("El correo o la contraseña no son correctos")).toBeVisible();
    });

    const password = editor.getByLabel("Contraseña", { exact: true });
    await expect(password).toHaveAttribute("type", "password");
    await editor.getByRole("button", { name: "Mostrar contraseña" }).click();
    await expect(password).toHaveAttribute("type", "text");
    await editor.getByRole("button", { name: "Ocultar contraseña" }).click();
    await expect(password).toHaveAttribute("type", "password");

    await password.fill(PASSWORD);
    await editor.getByRole("button", { name: "Entrar" }).click();
    await expect(editor).toHaveURL(/\/projects$/);
    await expect(editor.getByRole("heading", { name: "Proyectos" })).toBeVisible();
    await shot(editor, "desktop-03-proyectos");
  });

  await test.step("crear el proyecto", async () => {
    await editor.getByRole("button", { name: "Nuevo proyecto" }).click();
    const dialog = editor.getByRole("dialog", { name: "Nuevo proyecto" });
    await expect(dialog).toBeVisible();
    await editorLog.tolerating(async () => {
      await dialog.getByRole("button", { name: "Crear proyecto" }).click();
      await expect(dialog.getByRole("alert")).toBeVisible();
    });
    await shot(editor, "desktop-04-nuevo-proyecto");
    await dialog.getByLabel("Nombre del proyecto").fill(`   `);
    await editorLog.tolerating(async () => {
      await dialog.getByLabel("Cliente").fill("Andina Films");
      await dialog.getByRole("button", { name: "Crear proyecto" }).click();
      await expect(dialog.getByRole("alert")).toBeVisible();
    });
    await dialog.getByLabel("Nombre del proyecto").fill(projectName);
    await dialog.getByRole("button", { name: "Crear proyecto" }).click();
    await expect(editor).toHaveURL(/\/projects\/\d+$/);
    await expect(editor.getByRole("heading", { name: "Todavía no hay una versión para revisar" })).toBeVisible();
    await expect(editor.getByText("Sin versiones")).toBeVisible();
    await shot(editor, "desktop-05-espacio-vacio");
  });

  await test.step("subir la v1 con progreso", async () => {
    await editor.getByRole("button", { name: "Subir versión" }).first().click();
    const dialog = editor.getByRole("dialog", { name: "Subir versión" });
    await expect(dialog).toBeVisible();
    await dialog.getByLabel("Elegir archivo de video").setInputFiles({
      name: "notas.txt",
      mimeType: "text/plain",
      buffer: Buffer.from("no es un video"),
    });
    await expect(dialog.getByText("Solo se admiten archivos MP4 o MOV.")).toBeVisible();
    await shot(editor, "desktop-06-subida-rechazada");
    await dialog.getByLabel("Elegir archivo de video").setInputFiles(media.horizontal);
    await expect(dialog.getByText(/\.mp4$/)).toBeVisible();
    await shot(editor, "desktop-07-subida-archivo");
    await dialog.getByRole("button", { name: "Subir", exact: true }).click();
    await expect(editor).toHaveURL(/\/projects\/\d+\/v\/1$/);
    await expect(editor.getByRole("heading", { name: "Preparando la versión" })).toBeVisible();
    await expect(editor.getByText("Procesando", { exact: true }).first()).toBeVisible();
    await shot(editor, "desktop-08-procesando");
    await expect(editor.locator("video")).toBeVisible({ timeout: PROCESSING });
    await expect(editor.getByText("En revisión", { exact: true })).toBeVisible();
    await expect(editor.getByRole("button", { name: "Subir versión" })).toBeDisabled();
    await expect(editor.getByText("No se puede subir otra versión hasta que el cliente pida cambios")).toBeVisible();
  });

  await test.step("transcripción y subtítulos", async () => {
    await editor.getByRole("tab", { name: "Transcripción" }).click();
    const rows = editor.locator(".row");
    await expect(rows.first()).toBeVisible();
    const total = await rows.count();
    expect(total).toBeGreaterThan(0);
    await editor.getByLabel("Buscar en la transcripción").fill("SPOT");
    await expect(editor.locator(".count")).toContainText(/resultado/);
    await expect(editor.locator("mark").first()).toBeVisible();
    await editor.getByLabel("Buscar en la transcripción").fill("zzzzzz");
    await expect(editor.getByText("No hay coincidencias para «zzzzzz».")).toBeVisible();
    await editor.getByLabel("Buscar en la transcripción").fill("");
    await shot(editor, "desktop-09-transcripcion");
    await rows.nth(Math.min(1, total - 1)).click();
    const video = editor.locator("video");
    await expect.poll(() => video.evaluate((element: HTMLVideoElement) => element.currentTime)).toBeGreaterThan(0.5);
    const cc = editor.getByRole("button", { name: "Subtítulos" });
    await cc.click();
    await expect.poll(() => video.evaluate((element: HTMLVideoElement) => element.textTracks[0]?.mode)).toBe("showing");
    await cc.click();
    await expect
      .poll(() => video.evaluate((element: HTMLVideoElement) => element.textTracks[0]?.mode))
      .toBe("disabled");
    await editor.getByRole("tab", { name: "Comentarios" }).click();
  });

  let link = "";
  await test.step("copiar el link de revisión", async () => {
    await editor.getByRole("button", { name: "Copiar link" }).click();
    await expect(editor.getByRole("button", { name: "Copiado" })).toBeVisible();
    link = await editor.evaluate(() => navigator.clipboard.readText());
    expect(link).toMatch(/\/r\/[\w-]{20,}$/);
  });

  const phoneContext = await phone(browser);
  const client = await phoneContext.newPage();
  const clientLog = new Console("celular", client);
  watchers.push(clientLog);

  await test.step("el cliente abre el link en el celular y escribe su nombre", async () => {
    await client.goto(link);
    const dialog = client.getByRole("dialog", { name: "¿Cómo te llamas?" });
    await expect(dialog).toBeVisible();
    await expect(client.getByRole("button", { name: "Cerrar" })).toHaveCount(0);
    await shot(client, "mobile-01-nombre");
    await dialog.getByRole("button", { name: "Continuar" }).click();
    await expect(dialog.getByText("Escribe tu nombre para continuar.")).toBeVisible();
    await dialog.getByLabel("Tu nombre").fill(CLIENT);
    await dialog.getByRole("button", { name: "Continuar" }).click();
    await expect(dialog).toBeHidden();
    await expect(client).toHaveURL(/\/r\/[\w-]+\/v\/1$/);
    await expect(client.locator("video")).toBeVisible();
    await expect(client.getByText(`No soy ${CLIENT}`)).toBeVisible();
    await expect(client.getByRole("button", { name: "Subir versión" })).toHaveCount(0);
    await expect(client.getByRole("button", { name: "Copiar link" })).toHaveCount(0);
    await shot(client, "mobile-02-revision");
  });

  await test.step("el cliente comenta con dibujo usando el dedo", async () => {
    await seekTimeline(client, 0.3);
    await expect(client.locator(".time .now")).not.toHaveText("00:00:00");
    const start = await timecode(client);
    await client.getByRole("button", { name: "Cuadro siguiente" }).tap();
    await expect(client.locator(".time .now")).not.toHaveText(start);
    const before = await timecode(client);
    await client.getByRole("button", { name: "Cuadro siguiente" }).tap();
    await expect(client.locator(".time .now")).not.toHaveText(before);
    await client.getByRole("button", { name: "Cuadro anterior" }).tap();
    await expect(client.locator(".time .now")).toHaveText(before);

    await client.getByRole("button", { name: "Comentar", exact: true }).tap();
    await expect(client.getByRole("toolbar", { name: "Herramientas de dibujo" })).toBeVisible();
    await expect(client.getByRole("button", { name: "Deshacer" })).toBeDisabled();
    const canvas = client.locator("fn-drawing canvas");
    const area = await box(canvas);
    await touchStroke(client, [
      inside(area, 0.1, 0.15),
      inside(area, 0.14, 0.2),
      inside(area, 0.18, 0.18),
      inside(area, 0.22, 0.25),
    ]);
    await expect(client.getByRole("button", { name: "Deshacer" })).toBeEnabled();
    await client.getByRole("button", { name: "Rectángulo" }).tap();
    await touchStroke(client, [inside(area, 0.05, 0.05), inside(area, 0.3, 0.3)]);
    await client.getByRole("button", { name: "Flecha" }).tap();
    await touchStroke(client, [inside(area, 0.5, 0.8), inside(area, 0.5, 0.95)]);
    await client.getByRole("button", { name: "Deshacer" }).tap();
    await shot(client, "mobile-03-compositor-dibujo");

    const composer = client.getByRole("form", { name: "Comentario" });
    await composer.scrollIntoViewIfNeeded();
    await clientLog.tolerating(async () => {
      await composer.getByRole("button", { name: "Guardar" }).tap();
      await expect(composer.getByRole("alert")).toBeVisible();
    });
    await composer.getByLabel("Comentario").fill("El logo se ve muy chico. Agrándalo y ponlo en azul.");
    await composer.getByRole("button", { name: "Guardar" }).tap();
    await expect(composer).toBeHidden();

    const first = client.locator(".item", { hasText: "El logo se ve muy chico" });
    await expect(first).toBeVisible();
    await expect(first.locator("fn-thumb path")).toHaveCount(2);
    const saved = await text(first.locator(".time"));
    expect(saved).toBe(before);
    await expect(client.getByRole("button", { name: new RegExp(`Comentario de ${CLIENT} en ${saved}`) })).toBeVisible();
    await shot(client, "mobile-04-comentario-guardado");
  });

  await test.step("precisión de cuadro: el comentario vuelve a su cuadro y a su dibujo", async () => {
    await seekTimeline(client, 0.8);
    await expect(client.locator(".time .now")).not.toHaveText(await text(client.locator(".item .time").first()));
    await client.locator(".item .open").first().tap();
    const saved = await text(client.locator(".item .time").first());
    await expect.poll(() => timecode(client)).toBe(saved);
    await expect(client.locator(".item.focused")).toHaveCount(1);
  });

  await test.step("más comentarios, edición y borrado", async () => {
    for (const [fraction, text] of [
      [0.6, "El texto de abajo casi no se lee, súbele el tamaño y ponlo en blanco."],
      [0.45, "¡Me encanta cómo se ve este plano!"],
      [0.9, "Comentario de prueba para borrar."],
    ] as const) {
      await seekTimeline(client, fraction);
      await client.getByRole("button", { name: "Comentar", exact: true }).tap();
      const composer = client.getByRole("form", { name: "Comentario" });
      await composer.getByLabel("Comentario").fill(text);
      await composer.getByRole("button", { name: "Guardar" }).tap();
      await expect(client.locator(".item", { hasText: text })).toBeVisible();
    }
    const items = client.locator(".item");
    await expect(items).toHaveCount(4);
    const times = await items.locator(".time").allInnerTexts();
    expect([...times]).toEqual([...times].sort());

    const doomed = client.locator(".item", { hasText: "Comentario de prueba para borrar." });
    await doomed.getByRole("button", { name: "Borrar", exact: true }).tap();
    await doomed.getByRole("button", { name: "Sí, borrar" }).tap();
    await expect(items).toHaveCount(3);

    const praise = client.locator(".item", { hasText: "Me encanta" });
    await praise.getByRole("button", { name: "Editar", exact: true }).tap();
    const composer = client.getByRole("form", { name: "Comentario" });
    await expect(composer.getByText("Editar comentario")).toBeVisible();
    await composer.getByLabel("Comentario").fill("¡Me encanta cómo se ve este plano, quedó perfecto!");
    await composer.getByRole("button", { name: "Guardar" }).tap();
    await expect(client.locator(".item", { hasText: "quedó perfecto" })).toBeVisible();
    await expect(client.getByRole("tab", { name: /Comentarios/ })).toContainText("3");
    await shot(client, "mobile-05-comentarios");
  });

  await test.step("el cliente pide cambios", async () => {
    const bar = client.locator(".bar");
    await bar.getByRole("button", { name: "Pedir cambios" }).tap();
    const dialog = client.getByRole("dialog", { name: "Pedir cambios" });
    await expect(dialog.getByText("3 comentarios nuevos")).toBeVisible();
    await expect(dialog.getByText("0 tareas abiertas")).toBeVisible();
    await shot(client, "mobile-06-pedir-cambios");
    await dialog.getByRole("button", { name: "Enviar cambios" }).tap();
    await expect(dialog).toBeHidden();
    await expect(client.getByText(/pidió cambios|Pedir cambios/).first()).toBeVisible();
    await expect(client.getByRole("button", { name: "Comentar", exact: true })).toHaveCount(0);
    await expect(bar.getByRole("button")).toHaveCount(0);
    await expect(client.getByText("Generando las tareas…").or(client.locator(".task").first())).toBeVisible();
    await expect(client.locator(".task").first()).toBeVisible({ timeout: AI });
    await shot(client, "mobile-07-tareas");
  });

  await test.step("el editor ve las tareas y sus comentarios de origen", async () => {
    await editor.reload();
    await expect(editor.getByText("Cambios pedidos", { exact: true }).first()).toBeVisible();
    await editor.getByRole("tab", { name: /Cambios/ }).click();
    const tasks = editor.locator(".task");
    await expect(tasks.first()).toBeVisible();
    const count = await tasks.count();
    expect(count).toBeGreaterThan(0);
    await expect(tasks.first().locator(".sources .source").first()).toBeVisible();
    await tasks.first().locator(".head").click();
    const at = await text(tasks.first().locator(".time"));
    await expect.poll(async () => (await timecode(editor)).slice(0, 5)).toBe(at);
    await expect(editor.getByRole("button", { name: "Comentar", exact: true })).toHaveCount(0);
    await shot(editor, "desktop-10-cambios");
    await editor.getByRole("tab", { name: "Comentarios" }).click();
    await expect(editor.locator(".item").first()).toBeVisible();
    await expect(editor.locator(".item .actions")).toHaveCount(0);
    await shot(editor, "desktop-11-comentarios");
    await editor.getByRole("tab", { name: "Asistente" }).click();
    await expect(editor.getByRole("button", { name: "¿Qué falta para poder aprobar?" })).toBeVisible();
    await shot(editor, "desktop-12-asistente-vacio");
    await editor.getByRole("tab", { name: "Comentarios" }).click();
  });

  await test.step("subir la v2", async () => {
    const upload = editor.getByRole("button", { name: "Subir versión" }).first();
    await expect(upload).toBeEnabled();
    await upload.click();
    const dialog = editor.getByRole("dialog", { name: "Subir versión" });
    await dialog.getByLabel("Elegir archivo de video").setInputFiles(media.second);
    await dialog.getByRole("button", { name: "Subir", exact: true }).click();
    await expect(editor).toHaveURL(/\/projects\/\d+\/v\/2$/);
    await expect(editor.getByRole("heading", { name: "Preparando la versión" })).toBeVisible();
    await expect(editor.locator("video")).toBeVisible({ timeout: PROCESSING });
    await expect(editor.getByRole("link", { name: /^v1/ })).toBeVisible();
    await editor.getByRole("tab", { name: /Cambios/ }).click();
    await expect(editor.getByText("Verificando…").first().or(editor.locator(".verdict fn-tag").first())).toBeVisible({
      timeout: AI,
    });
    await expect(editor.getByText("Verificando…")).toHaveCount(0, { timeout: AI });
    await expect(editor.locator(".check").first()).toBeVisible();
    await expect(editor.locator(".check .confirm")).toHaveCount(0);
    await shot(editor, "desktop-13-verificacion-editor");
  });

  const clientDesktopContext = await desktop(browser);
  const reviewer = await clientDesktopContext.newPage();
  const reviewerLog = new Console("cliente", reviewer);
  watchers.push(reviewerLog);

  await test.step("el cliente ve la verificación a 1440 px", async () => {
    await reviewer.goto(link);
    const dialog = reviewer.getByRole("dialog", { name: "¿Cómo te llamas?" });
    await dialog.getByLabel("Tu nombre").fill(CLIENT);
    await dialog.getByRole("button", { name: "Continuar" }).click();
    await expect(reviewer).toHaveURL(/\/v\/2$/);
    await expect(reviewer.locator("video")).toBeVisible();
    await reviewer.getByRole("tab", { name: /Cambios/ }).click();
    const checks = reviewer.locator(".check");
    await expect(checks.first()).toBeVisible();
    const frames = checks.first().locator("img");
    if ((await frames.count()) > 0) {
      await expect
        .poll(() => frames.first().evaluate((image: HTMLImageElement) => image.naturalWidth))
        .toBeGreaterThan(0);
    }
    await expect(reviewer.getByText(/Resuelta|No resuelta|Sin confirmar|Sin verificar/).first()).toBeVisible();
    await shot(reviewer, "desktop-14-verificacion-antes-despues");
    if ((await frames.count()) > 0) {
      await frames.first().click();
      const zoom = reviewer.getByRole("dialog");
      await expect(zoom).toBeVisible();
      await shot(reviewer, "desktop-15-cuadro-ampliado");
      await zoom.getByRole("button", { name: "Cerrar" }).first().click();
      await expect(zoom).toBeHidden();
    }
  });

  await test.step("el cliente confirma tareas y puede deshacer", async () => {
    const tasks = reviewer.locator(".task").filter({ has: reviewer.locator(".confirm") });
    const total = await tasks.count();
    expect(total).toBeGreaterThan(0);
    const first = tasks.first();
    await first.getByRole("button", { name: "Cerrar" }).click();
    await expect(first.getByText(`Cerrada por ${CLIENT}`)).toBeVisible();
    await expect(first.getByRole("button", { name: "Reabrir" })).toBeVisible();
    await first.getByRole("button", { name: "Reabrir" }).click();
    await expect(first.getByText(`Sigue pendiente por ${CLIENT}`)).toBeVisible();
    await first.getByRole("button", { name: "Cerrar" }).click();
    await expect(first.getByText(`Cerrada por ${CLIENT}`)).toBeVisible();
    if (total > 1) {
      const second = tasks.nth(1);
      await second.getByRole("button", { name: "Sigue pendiente" }).click();
      await expect(second.getByText(`Sigue pendiente por ${CLIENT}`)).toBeVisible();
    }
  });

  await test.step("teclado: espacio, flechas y C", async () => {
    await reviewer.getByRole("tab", { name: "Comentarios" }).click();
    await reviewer.locator("body").click({ position: { x: 5, y: 5 } });
    const video = reviewer.locator("video");
    await reviewer.keyboard.press("Space");
    await expect.poll(() => video.evaluate((element: HTMLVideoElement) => element.paused)).toBe(false);
    await reviewer.keyboard.press("Space");
    await expect.poll(() => video.evaluate((element: HTMLVideoElement) => element.paused)).toBe(true);
    await clickTimeline(reviewer, 0.5);
    await expect(reviewer.locator(".time .now")).not.toHaveText("00:00:00");
    const before = await timecode(reviewer);
    await reviewer.keyboard.press("ArrowRight");
    await expect(reviewer.locator(".time .now")).not.toHaveText(before);
    await reviewer.keyboard.press("ArrowLeft");
    await expect(reviewer.locator(".time .now")).toHaveText(before);
    await reviewer.keyboard.press("c");
    const composer = reviewer.getByRole("form", { name: "Comentario" });
    await expect(composer).toBeVisible();
    await expect(composer.getByLabel("Comentario")).toBeFocused();
    await reviewer.keyboard.press("Space");
    await reviewer.keyboard.press("ArrowRight");
    await expect(composer.getByLabel("Comentario")).toHaveValue(" ");
    await composer.getByRole("button", { name: "Cancelar" }).click();
    await expect(composer).toBeHidden();
  });

  await test.step("el asistente responde con citas que saltan al video", async () => {
    await reviewer.getByRole("tab", { name: "Asistente" }).click();
    await expect(reviewer.getByRole("button", { name: "¿Qué cambios se pidieron en la última ronda?" })).toBeVisible();
    await shot(reviewer, "desktop-16-asistente-vacio");
    await reviewer
      .getByLabel("Pregunta para el asistente")
      .fill("¿Qué pidió el cliente sobre el logo y en qué momento? Cita la versión y el minuto.");
    await reviewer.getByRole("button", { name: "Enviar" }).click();
    const answer = reviewer.locator(".answer").last();
    await expect(answer).toBeVisible();
    await expect.poll(async () => (await text(answer)).length, { timeout: AI }).toBeGreaterThan(20);
    await expect(reviewer.locator(".answer.streaming")).toHaveCount(0, { timeout: AI });
    const cite = answer.locator(".cite").first();
    await expect(cite).toBeVisible();
    await shot(reviewer, "desktop-17-asistente-citas");
    const label = await text(cite);
    const match = /^v(\d+) · (\d{2}):(\d{2})/.exec(label);
    expect(match).not.toBeNull();
    await cite.click();
    await expect(reviewer).toHaveURL(new RegExp(`/v/${match?.[1]}$`));
    await expect(reviewer.locator("video")).toBeVisible();
    const seconds = Number(match?.[2]) * 60 + Number(match?.[3]);
    await expect
      .poll(() => reviewer.locator("video").evaluate((element: HTMLVideoElement) => element.currentTime), {
        timeout: 20_000,
      })
      .toBeGreaterThanOrEqual(seconds);
    await expect(reviewer.locator(".time .now")).not.toHaveText("00:00:00");
    await expect(reviewer.locator(".bubble")).toHaveCount(1);
    await reviewer.getByRole("link", { name: /^v2/ }).click();
    await expect(reviewer).toHaveURL(/\/v\/2$/);
    await expect(reviewer.locator(".bubble")).toHaveCount(1);
  });

  await test.step("el cliente aprueba la v2", async () => {
    await reviewer.getByRole("button", { name: "Aprobar" }).click();
    const dialog = reviewer.getByRole("dialog", { name: "Aprobar versión" });
    await expect(dialog.getByText(/tareas? (sigue|siguen) abiertas?|No quedan tareas abiertas/)).toBeVisible();
    await shot(reviewer, "desktop-18-aprobar");
    await dialog.getByRole("button", { name: "Aprobar", exact: true }).click();
    await expect(reviewer.getByText(`Aprobada por ${CLIENT}`)).toBeVisible();
    await expect(reviewer.getByRole("button", { name: "Aprobar" })).toHaveCount(0);
    await expect(reviewer.getByRole("button", { name: "Pedir cambios" })).toHaveCount(0);
    await expect(reviewer.getByRole("button", { name: "Comentar", exact: true })).toHaveCount(0);
    await expect(reviewer.getByText("Aprobado", { exact: true })).toBeVisible();
    await shot(reviewer, "desktop-19-aprobado-cliente");
  });

  await test.step("el editor ve el proyecto aprobado y no puede subir", async () => {
    await editor.reload();
    await expect(editor.getByText("Aprobado", { exact: true }).first()).toBeVisible();
    await expect(editor.getByText(`Aprobada por ${CLIENT}`)).toBeVisible();
    await expect(editor.getByRole("button", { name: "Subir versión" })).toBeDisabled();
    await editor.getByRole("link", { name: "Volver a proyectos" }).click();
    await expect(editor.getByText(projectName)).toBeVisible();
    await shot(editor, "desktop-20-proyectos-aprobado");
  });

  await test.step("el cliente en celular: versión anterior de solo lectura", async () => {
    await client.reload();
    await expect(client.locator("video")).toBeVisible();
    await client.getByRole("link", { name: /^v1/ }).tap();
    await expect(client.getByText(/versión anterior/)).toBeVisible();
    await expect(client.getByRole("button", { name: "Comentar", exact: true })).toHaveCount(0);
    await client.getByRole("link", { name: "Ir a la última" }).tap();
    await expect(client).toHaveURL(/\/v\/2$/);
    await shot(client, "mobile-08-aprobado");
  });

  await test.step("cerrar sesión, link inválido y página inexistente", async () => {
    const stranger = await (await desktop(browser)).newPage();
    const strangerLog = new Console("extraño", stranger);
    watchers.push(strangerLog);
    await strangerLog.tolerating(async () => {
      await stranger.goto("/r/enlace-que-no-existe");
      await expect(stranger.getByRole("heading", { name: "Este link de revisión no es válido" })).toBeVisible();
    });
    await expect(stranger.getByText(projectName)).toHaveCount(0);
    await shot(stranger, "desktop-21-link-invalido");
    await stranger.goto("/ruta/que/no/existe");
    await expect(stranger.getByRole("heading", { name: "Página no encontrada" })).toBeVisible();
    await stranger.close();

    await editor.goto("/projects");
    await editor.getByRole("button", { name: "Cerrar sesión" }).click();
    await expect(editor).toHaveURL(/\/login$/);
    await editorLog.tolerating(async () => {
      await editor.goto("/projects");
      await expect(editor).toHaveURL(/\/login\?next=%2Fprojects$/);
    });
    await login(editor, EMAIL, PASSWORD);
  });

  const problems = watchers.flatMap((watcher) => watcher.problems);
  expect(problems, `consola del navegador:\n${problems.join("\n")}`).toEqual([]);

  await editorContext.close();
  await phoneContext.close();
  await clientDesktopContext.close();
});
