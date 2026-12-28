"use client";

import { useEffect } from "react";
import { useRouter, useSearchParams } from "next/navigation";

import { setToken } from "@/lib/auth";

export default function CallbackPage() {
  const router = useRouter();
  const params = useSearchParams();

  useEffect(() => {
    const token = params.get("token");
    if (token) {
      setToken(token);
      router.replace("/dashboard");
    } else {
      router.replace("/login");
    }
  }, [params, router]);

  return null;
}
