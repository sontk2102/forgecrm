import { useEffect, useState } from "react";
export interface Route { path: string; query: URLSearchParams }
export function parseHash(): Route {
  const raw = window.location.hash.replace(/^#/, "") || "/dashboard";
  const [path, qs] = raw.split("?");
  return { path: path || "/dashboard", query: new URLSearchParams(qs ?? "") };
}
export function navigate(path: string): void {
  window.location.hash = path.startsWith("/") ? path : `/${path}`;
}
export function useRoute(): Route {
  const [route, setRoute] = useState<Route>(() => parseHash());
  useEffect(() => {
    const onChange = () => { setRoute(parseHash()); window.scrollTo(0, 0); };
    window.addEventListener("hashchange", onChange);
    return () => window.removeEventListener("hashchange", onChange);
  }, []);
  return route;
}
