import { toast as sonner } from "vue-sonner";

type ErrorArgs = Parameters<typeof sonner.error>;

/**
 * vue-sonner's toast, except errors stay until dismissed (design: "Fehler bleiben stehen").
 * Styling lives in styles/fx.css ([data-sonner-toaster]).
 */
export const toast = Object.assign((...args: Parameters<typeof sonner>) => sonner(...args), sonner, {
  error: (message: ErrorArgs[0], data?: ErrorArgs[1]) => sonner.error(message, { duration: Infinity, closeButton: true, ...data }),
});
