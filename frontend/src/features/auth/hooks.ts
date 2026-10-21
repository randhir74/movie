"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import type { Portal } from "@/config/routes";

import { authApi } from "./api";
import type { CreateInvestorRequest, VerifyOtpRequest } from "./types";

export const authKeys = {
  me: (portal: Portal) => ["auth", portal, "me"] as const,
};

export function useMe(portal: Portal) {
  return useQuery({ queryKey: authKeys.me(portal), queryFn: () => authApi.me(portal) });
}

export function useSendOtp(portal: Portal) {
  return useMutation({
    mutationFn: (phoneNumber: string) => authApi.sendOtp(portal, { phone_number: phoneNumber }),
  });
}

export function useVerifyOtp(portal: Portal) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: VerifyOtpRequest) => authApi.verifyOtp(portal, body),
    onSuccess: () => qc.invalidateQueries({ queryKey: authKeys.me(portal) }),
  });
}

export function useCreateInvestor() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: CreateInvestorRequest) => authApi.createInvestor(body),
    onSuccess: (me) => qc.setQueryData(authKeys.me("investor"), me),
  });
}

export function useLogout(portal: Portal) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: () => authApi.logout(portal),
    onSettled: () => qc.clear(),
  });
}
