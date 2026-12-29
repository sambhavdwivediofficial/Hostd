"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";

import { isAuthenticated } from "@/lib/auth";

export function useGuestOnly() {
  const router = useRouter();
  const [checking, setChecking] = useState(true);

  useEffect(() => {
    function check() {
      if (isAuthenticated()) {
        router.replace("/dashboard");
      } else {
        setChecking(false);
      }
    }

    check();

    function onPageShow(e: PageTransitionEvent) {
      if (e.persisted) {
        check();
      }
    }

    window.addEventListener("pageshow", onPageShow);
    return () => window.removeEventListener("pageshow", onPageShow);
  }, [router]);

  return checking;
}
