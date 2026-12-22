const lastReloadKey = "appStaleBuildReloadAt";
const reloadCooldownMs = 10_000;

let reloadingIntoNewBuild = false;

export const isReloadingIntoNewBuild = () => reloadingIntoNewBuild;

// A deploy removes the previous build's hashed chunks, so a tab opened before it
// fails on its next lazy route. Reloading picks up the new build. The cooldown
// stops a reload loop when a chunk is missing for another reason; that error is
// left to the error boundary instead.
export const reloadOnStaleBuild = () => {
  window.addEventListener("vite:preloadError", () => {
    const now = Date.now();
    try {
      const lastReload = Number(window.sessionStorage.getItem(lastReloadKey));
      if (now - lastReload < reloadCooldownMs) {
        return;
      }
      window.sessionStorage.setItem(lastReloadKey, String(now));
    } catch {
      // Without storage the cooldown cannot be kept, and reloading could loop.
      return;
    }
    reloadingIntoNewBuild = true;
    window.location.reload();
  });
};
