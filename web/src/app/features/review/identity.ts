import { Injectable, signal } from "@angular/core";

export const NAME_KEY = "framenotes.client-name";

@Injectable({ providedIn: "root" })
export class Identity {
  readonly name = signal<string>(window.localStorage.getItem(NAME_KEY) ?? "");

  set(name: string): void {
    const trimmed = name.trim();
    window.localStorage.setItem(NAME_KEY, trimmed);
    this.name.set(trimmed);
  }

  clear(): void {
    window.localStorage.removeItem(NAME_KEY);
    this.name.set("");
  }
}
