"use client";

import { useMutation } from "@tanstack/react-query";

import { organizationApi } from "./api";
import type { UpdateOrganizationRequest } from "./types";

export function useUpdateOrganization() {
  return useMutation({
    mutationFn: (body: UpdateOrganizationRequest) => organizationApi.update(body),
  });
}
