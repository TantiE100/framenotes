import { Menu, MenuContent, MenuItem, MenuSeparator, MenuTrigger } from "@ui-sdk/react/menu";
import { OverlayHost } from "@ui-sdk/react/overlays";
import { Library, ListChecks, LogOut, MessageSquare, Plus, Search, Upload, Video } from "lucide-react";
import { type ReactNode, useState } from "react";
import { Link, NavLink, Outlet, useLocation, useNavigate } from "react-router";
import { Palette } from "@/app/Palette.tsx";
import { Mark } from "@/components/Logo.tsx";
import { Tip } from "@/components/Tip.tsx";
import { Toaster } from "@/components/Toaster.tsx";
import { useLogout, useMe } from "@/features/auth/auth.api.ts";
import { UploadProvider, useUploads } from "@/features/upload/Uploads.tsx";

const destinations = [
  { to: "/", label: "Biblioteca", icon: Library, match: (path: string) => path === "/" || path.startsWith("/m/") },
  { to: "/tasks", label: "Pendientes", icon: ListChecks, match: (path: string) => path.startsWith("/tasks") },
  { to: "/ask", label: "Preguntar", icon: MessageSquare, match: (path: string) => path.startsWith("/ask") },
] as const;

function NewMeeting({ children, side }: { children: ReactNode; side: "right" | "top" }) {
  const uploads = useUploads();
  const navigate = useNavigate();
  return (
    <Menu
      onAction={(value) => {
        if (value === "upload") {
          uploads.pick();
        } else {
          navigate("/record");
        }
      }}
    >
      {children}
      <MenuContent side={side} align="start" sideOffset={10}>
        <MenuItem value="upload">
          <Upload size={16} aria-hidden="true" />
          Subir una grabación
        </MenuItem>
        <MenuItem value="record">
          <Video size={16} aria-hidden="true" />
          Grabar pantalla o cámara
        </MenuItem>
      </MenuContent>
    </Menu>
  );
}

function Account({ side }: { side: "right" | "top" }) {
  const me = useMe();
  const logout = useLogout();
  const navigate = useNavigate();
  const name = me.data?.name ?? "";
  return (
    <Menu
      onAction={async () => {
        await logout.mutateAsync();
        navigate("/login", { replace: true });
      }}
    >
      <MenuTrigger className="account" aria-label={`Cuenta de ${name}`}>
        <span className="account-initial">{name.charAt(0).toUpperCase()}</span>
      </MenuTrigger>
      <MenuContent side={side} align="end" sideOffset={10}>
        <div className="account-card">
          <p className="account-name">{name}</p>
          <p className="account-email">{me.data?.email}</p>
        </div>
        <MenuSeparator />
        <MenuItem value="logout">
          <LogOut size={16} aria-hidden="true" />
          Cerrar sesión
        </MenuItem>
      </MenuContent>
    </Menu>
  );
}

export function Shell() {
  return (
    <UploadProvider>
      <ShellFrame />
    </UploadProvider>
  );
}

function ShellFrame() {
  const location = useLocation();
  const [paletteOpen, setPaletteOpen] = useState(false);
  return (
    <div className="shell">
      <nav className="rail" aria-label="Principal">
        <Link to="/" className="rail-logo" aria-label="Framenotes, ir a la biblioteca">
          <Mark size={28} />
        </Link>
        <div className="rail-nav">
          {destinations.map((destination) => (
            <NavLink
              key={destination.to}
              to={destination.to}
              className="rail-link"
              aria-current={destination.match(location.pathname) ? "page" : undefined}
              data-active={destination.match(location.pathname) || undefined}
            >
              <destination.icon size={22} aria-hidden="true" />
              <span>{destination.label}</span>
            </NavLink>
          ))}
          <button type="button" className="rail-link" onClick={() => setPaletteOpen(true)}>
            <Search size={22} aria-hidden="true" />
            <span>Buscar</span>
          </button>
        </div>
        <div className="rail-foot">
          <NewMeeting side="right">
            <Tip label="Nueva reunión" side="right">
              <MenuTrigger className="rail-new" aria-label="Nueva reunión">
                <Plus size={22} aria-hidden="true" />
              </MenuTrigger>
            </Tip>
          </NewMeeting>
          <Account side="right" />
        </div>
      </nav>
      <header className="topbar">
        <Link to="/" aria-label="Framenotes, ir a la biblioteca">
          <Mark size={26} />
        </Link>
        {location.pathname === "/" ? (
          <p className="topbar-title">Framenotes</p>
        ) : (
          <button type="button" className="topbar-search" onClick={() => setPaletteOpen(true)}>
            <Search size={18} aria-hidden="true" />
            Buscar en tu biblioteca
          </button>
        )}
      </header>
      <div className="main">
        <Outlet />
      </div>
      <nav className="bottombar" aria-label="Principal">
        <NavLink to="/" className="bottom-link" data-active={destinations[0].match(location.pathname) || undefined}>
          <Library size={22} aria-hidden="true" />
          <span>Biblioteca</span>
        </NavLink>
        <NavLink
          to="/tasks"
          className="bottom-link"
          data-active={destinations[1].match(location.pathname) || undefined}
        >
          <ListChecks size={22} aria-hidden="true" />
          <span>Pendientes</span>
        </NavLink>
        <NewMeeting side="top">
          <MenuTrigger className="bottom-new" aria-label="Nueva reunión">
            <Plus size={24} aria-hidden="true" />
          </MenuTrigger>
        </NewMeeting>
        <NavLink to="/ask" className="bottom-link" data-active={destinations[2].match(location.pathname) || undefined}>
          <MessageSquare size={22} aria-hidden="true" />
          <span>Preguntar</span>
        </NavLink>
        <div className="bottom-link bottom-account">
          <Account side="top" />
          <span>Cuenta</span>
        </div>
      </nav>
      <Palette open={paletteOpen} onOpenChange={setPaletteOpen} />
      <Toaster />
      <OverlayHost />
    </div>
  );
}
