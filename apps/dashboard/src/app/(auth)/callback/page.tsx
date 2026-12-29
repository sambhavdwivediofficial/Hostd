"use client";

import { useEffect } from "react";
import { useRouter, useSearchParams } from "next/navigation";

import { useAuth } from "@/hooks/useAuth";

export default function CallbackPage() {
  const router = useRouter();
  const params = useSearchParams();
  const { completeAuth } = useAuth();

  useEffect(() => {
    const token = params.get("token");
    if (token) {
      completeAuth(token);
    } else {
      router.replace("/login");
    }
  }, [params, router, completeAuth]);

  return null;
}
