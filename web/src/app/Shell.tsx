import { Menu, MenuContent, MenuItem, MenuSeparator, MenuTrigger } from "@ui-sdk/react/menu";
import { Home, LayoutTemplate, LogOut, SlidersHorizontal } from "lucide-react";
import { Link, NavLink, Outlet, useLocation, useNavigate } from "react-router";
import { Mark } from "@/components/Logo.tsx";
import { Toaster } from "@/components/Toaster.tsx";
import { useLogout, useMe } from "@/features/auth/auth.api.ts";

const destinations = [
  { to: "/", label: "Inicio", icon: Home, match: (path: string) => path === "/" || path.startsWith("/p/") },
  {
    to: "/templates",
    label: "Plantillas",
    icon: LayoutTemplate,
    match: (path: string) => path.startsWith("/templates"),
  },
  {
    to: "/preferences",
    label: "Preferencias",
    icon: SlidersHorizontal,
    match: (path: string) => path.startsWith("/preferences"),
  },
] as const;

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
  const location = useLocation();
  const editing = /^\/p\/\d+$/.test(location.pathname);
  return (
    <div className="shell" data-compact={editing || undefined}>
      <nav className="rail" aria-label="Principal">
        <Link to="/" className="rail-logo" aria-label="Framenotes, ir al inicio">
          <Mark size={28} />
        </Link>
        <div className="rail-nav">
          {destinations.map((destination) => (
            <NavLink
              key={destination.to}
              to={destination.to}
              className="rail-link"
              aria-label={destination.label}
              data-active={destination.match(location.pathname) || undefined}
            >
              <destination.icon size={22} aria-hidden="true" />
              <span>{destination.label}</span>
            </NavLink>
          ))}
        </div>
        <div className="rail-foot">
          <Account side="right" />
        </div>
      </nav>
      <div className="main">
        <Outlet />
      </div>
      <nav className="bottombar" aria-label="Principal">
        {destinations.map((destination) => (
          <NavLink
            key={destination.to}
            to={destination.to}
            className="bottom-link"
            data-active={destination.match(location.pathname) || undefined}
          >
            <destination.icon size={22} aria-hidden="true" />
            <span>{destination.label}</span>
          </NavLink>
        ))}
        <div className="bottom-link bottom-account">
          <Account side="top" />
          <span>Cuenta</span>
        </div>
      </nav>
      <Toaster />
    </div>
  );
}
