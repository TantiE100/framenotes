import { type ComponentType, useEffect, useState } from "react";

type IconComponent = ComponentType<{ size?: number; strokeWidth?: number; color?: string }>;

type IconMap = Record<string, IconComponent>;

let pending: Promise<IconMap> | undefined;

export function loadIcons(): Promise<IconMap> {
  pending ??= import("lucide-react").then((module) => module.icons as unknown as IconMap);
  return pending;
}

export function pascal(name: string): string {
  return name
    .split("-")
    .map((part) => part.charAt(0).toUpperCase() + part.slice(1))
    .join("");
}

export function useIcon(name: string): IconComponent | null {
  const [icons, setIcons] = useState<IconMap | null>(null);
  useEffect(() => {
    let active = true;
    void loadIcons().then((map) => {
      if (active) {
        setIcons(map);
      }
    });
    return () => {
      active = false;
    };
  }, []);
  return icons?.[pascal(name)] ?? null;
}
