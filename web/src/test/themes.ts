import type { Family, Theme } from "@/lib/types.ts";

export const themes: Record<Family, Theme> = {
  academic: {
    family: "academic",
    colors: {
      background: "#FFFFFF",
      surface: "#F3F0E8",
      text: "#1D2433",
      muted: "#5E6677",
      primary: "#1F3A5F",
      on_primary: "#FFFFFF",
      accent: "#B8862B",
      grid: "#D9D5CA",
    },
    palette: ["#1F3A5F", "#B8862B", "#4F7CAC", "#8C3B3B", "#5B8266", "#7A6A9B"],
    fonts: {
      heading: { web: "Source Serif 4", office: "Source Serif 4" },
      body: { web: "Source Sans 3", office: "Source Sans 3" },
    },
    logo_asset_id: null,
    transition: "fade",
  },
  executive: {
    family: "executive",
    colors: {
      background: "#FFFFFF",
      surface: "#F4F5F7",
      text: "#0F172A",
      muted: "#64748B",
      primary: "#0F172A",
      on_primary: "#FFFFFF",
      accent: "#E8590C",
      grid: "#E2E8F0",
    },
    palette: ["#0F172A", "#E8590C", "#94A3B8", "#0E7490", "#CBD5E1", "#D97706"],
    fonts: { heading: { web: "Inter", office: "Inter" }, body: { web: "Inter", office: "Inter" } },
    logo_asset_id: null,
    transition: "slide",
  },
  proposal: {
    family: "proposal",
    colors: {
      background: "#FFF7EA",
      surface: "#FFFFFF",
      text: "#141414",
      muted: "#4B4B4B",
      primary: "#D9381E",
      on_primary: "#FFFFFF",
      accent: "#FFC21A",
      grid: "#E6DAC4",
    },
    palette: ["#D9381E", "#141414", "#FFC21A", "#0F766E", "#2563EB", "#EC4899"],
    fonts: { heading: { web: "Montserrat", office: "Montserrat" }, body: { web: "Open Sans", office: "Open Sans" } },
    logo_asset_id: null,
    transition: "slide",
  },
  data: {
    family: "data",
    colors: {
      background: "#FFFFFF",
      surface: "#F1F4F8",
      text: "#0B1220",
      muted: "#5B6778",
      primary: "#0B3B66",
      on_primary: "#FFFFFF",
      accent: "#F26B0F",
      grid: "#D3DAE4",
    },
    palette: ["#0B3B66", "#F26B0F", "#2E9CCA", "#7A8B99", "#3D8B5F", "#B5455C"],
    fonts: { heading: { web: "Roboto", office: "Roboto" }, body: { web: "Roboto", office: "Roboto" } },
    logo_asset_id: null,
    transition: "fade",
  },
  class: {
    family: "class",
    colors: {
      background: "#FFF8EC",
      surface: "#FFFFFF",
      text: "#2B2118",
      muted: "#6E5F50",
      primary: "#D4572B",
      on_primary: "#FFFFFF",
      accent: "#1F8A70",
      grid: "#EADFCB",
    },
    palette: ["#D4572B", "#1F8A70", "#F2B134", "#3E6FB0", "#8E5BA8", "#6F8F3A"],
    fonts: { heading: { web: "Nunito", office: "Nunito" }, body: { web: "Nunito", office: "Nunito" } },
    logo_asset_id: null,
    transition: "slide",
  },
};

export const instituteTheme: Theme = {
  family: "academic",
  colors: {
    background: "#FAF7F2",
    surface: "#F0E8DC",
    text: "#2A1F24",
    muted: "#6B5B61",
    primary: "#7A1E3A",
    on_primary: "#FFFFFF",
    accent: "#D98E04",
    grid: "#E3D8C8",
  },
  palette: ["#7A1E3A", "#D98E04", "#3F6C77", "#9B5A3C", "#5C7A4A", "#6A4C93"],
  fonts: { heading: { web: "Montserrat", office: "Montserrat" }, body: { web: "Open Sans", office: "Open Sans" } },
  logo_asset_id: 90,
  transition: "fade",
};

export const familyNames: Record<Family, string> = {
  academic: "Académica",
  executive: "Ejecutiva",
  proposal: "Propuesta",
  data: "Informe de datos",
  class: "Clase",
};

export const families: Family[] = ["academic", "executive", "proposal", "data", "class"];
