"use client";

import { Pencil, Settings } from "lucide-react";
import Link from "next/link";
import { useEffect, useId, useRef, useState } from "react";

import { routes } from "@filmxfund/shared/config/routes";

import { profileContent } from "../content";
import { LogoutButton } from "./logout-button";

const content = profileContent.profile;

const MENU_ITEM_CLASS =
  "flex w-full items-center gap-3 px-4 py-3 type-label text-fg transition-colors hover:bg-elevated disabled:text-fg-subtle";

/** Gear button with a small menu: edit profile and log out. */
export function SettingsMenu() {
  const [isOpen, setIsOpen] = useState(false);
  const menuId = useId();
  const containerRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (!isOpen) return;
    const closeOnOutsideClick = (event: PointerEvent) => {
      if (!containerRef.current?.contains(event.target as Node)) setIsOpen(false);
    };
    const closeOnEscape = (event: KeyboardEvent) => {
      if (event.key === "Escape") setIsOpen(false);
    };
    document.addEventListener("pointerdown", closeOnOutsideClick);
    document.addEventListener("keydown", closeOnEscape);
    return () => {
      document.removeEventListener("pointerdown", closeOnOutsideClick);
      document.removeEventListener("keydown", closeOnEscape);
    };
  }, [isOpen]);

  return (
    <div ref={containerRef} className="relative">
      <button
        type="button"
        aria-label={content.settings}
        aria-expanded={isOpen}
        aria-controls={menuId}
        onClick={() => setIsOpen((open) => !open)}
        className="grid size-11 place-items-center rounded-md text-fg-muted transition-colors hover:text-gold"
      >
        <Settings aria-hidden className="size-6" />
      </button>
      {isOpen && (
        <div
          id={menuId}
          className="absolute top-full right-0 z-10 mt-2 w-48 overflow-hidden rounded-md border border-line-strong bg-elevated shadow-2xl shadow-black/50"
        >
          <Link
            href={routes.editProfile}
            className={MENU_ITEM_CLASS}
            onClick={() => setIsOpen(false)}
          >
            <Pencil aria-hidden className="size-4" />
            {content.editProfile}
          </Link>
          <LogoutButton className={MENU_ITEM_CLASS} />
        </div>
      )}
    </div>
  );
}
