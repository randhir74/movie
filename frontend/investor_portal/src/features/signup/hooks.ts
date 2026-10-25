"use client";

import { useMutation, useQueryClient } from "@tanstack/react-query";

import { authKeys } from "@filmxfund/shared/features/auth/hooks";

import { PORTAL } from "@/config/portal";

import { signupApi } from "./api";
import type { CreateInvestorRequest } from "./types";

export function useCreateInvestor() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (body: CreateInvestorRequest) => signupApi.createInvestor(body),
    onSuccess: (me) => queryClient.setQueryData(authKeys.me(PORTAL), me),
  });
}
