import uiStyles from "@/components/ui/ui.module.css";

export function apiButton(variant: "primary" | "secondary" | "ghost" = "secondary"): string {
  return `${uiStyles.button} ${uiStyles[variant]}`;
}
