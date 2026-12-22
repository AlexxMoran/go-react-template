import { parseRouteId } from "@shared/lib/navigation";
import { useParams } from "react-router";

// Routes check their ids before the page is shown, so a page always has them.
export const useRouteId = (name: string): number => {
  const id = parseRouteId(useParams()[name]);
  if (id === null) {
    throw new Error(`The route has no valid ${name}`);
  }
  return id;
};
