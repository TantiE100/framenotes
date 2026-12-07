import { PDFDocument } from "pdf-lib";

export async function stamp(pdf: Uint8Array, title: string, author: string): Promise<Uint8Array> {
  const document = await PDFDocument.load(pdf);
  document.setTitle(title);
  document.setAuthor(author);
  document.setCreator("Framenotes");
  document.setProducer("Framenotes");
  return document.save();
}
