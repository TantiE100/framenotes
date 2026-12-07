import { Link } from "react-router";
import { Button } from "@/components/Button.tsx";
import { Empty } from "@/components/States.tsx";

export function NotFound() {
  return (
    <main className="page">
      <Empty
        title="No encontramos esta página"
        text="La dirección no existe o cambió. Vuelve a tu biblioteca para seguir."
        action={
          <Button variant="primary" render={<Link to="/" />}>
            Ir a la biblioteca
          </Button>
        }
      />
    </main>
  );
}
