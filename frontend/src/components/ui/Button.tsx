import type { ButtonHTMLAttributes, ReactNode } from "react";
import { cx } from "../../lib/classNames";
interface Props extends ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: "primary" | "secondary" | "ghost" | "danger";
  size?: "sm" | "md";
  children: ReactNode;
}
export function Button({ variant = "primary", size = "md", className, type = "button", ...rest }: Props) {
  return <button type={type} className={cx("btn", `btn-${variant}`, size === "sm" && "btn-sm", className)} {...rest} />;
}
