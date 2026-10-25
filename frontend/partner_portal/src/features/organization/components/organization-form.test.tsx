import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";

import { organizationContent } from "../content";
import type { Organization } from "../types";
import { OrganizationForm } from "./organization-form";

const replace = vi.fn();
vi.mock("next/navigation", () => ({ useRouter: () => ({ replace }) }));

const { setup, fields } = organizationContent;

const organization: Organization = {
  id: "org-1",
  partner_user_id: "partner-1",
  org_name: "",
  org_type: "",
  display_name: "",
  email: "studio@lanternpictures.in",
  cin: "",
  llpin: "",
  gstin: "",
  address: "",
  website: "",
  created_at: "2026-10-25T00:00:00Z",
  updated_at: "2026-10-25T00:00:00Z",
};

function mockFetch(status: number, body: unknown) {
  const fetchMock = vi.fn().mockResolvedValue(new Response(JSON.stringify(body), { status }));
  vi.stubGlobal("fetch", fetchMock);
  return fetchMock;
}

function renderForm() {
  const queryClient = new QueryClient({ defaultOptions: { mutations: { retry: false } } });
  return render(
    <QueryClientProvider client={queryClient}>
      <OrganizationForm organization={organization} verifiedEmail={organization.email} />
    </QueryClientProvider>,
  );
}

afterEach(() => {
  vi.unstubAllGlobals();
  replace.mockClear();
});

describe("OrganizationForm", () => {
  it("asks for the registration number that matches the organization type", async () => {
    const user = userEvent.setup();
    renderForm();

    expect(screen.getByText(fields.chooseTypeFirst)).toBeInTheDocument();
    await user.click(screen.getByRole("radio", { name: fields.orgType.options.PRIVATE_LIMITED }));
    expect(screen.getByLabelText(fields.cin.label)).toBeInTheDocument();
    await user.click(screen.getByRole("radio", { name: fields.orgType.options.LLP }));
    expect(screen.queryByLabelText(fields.cin.label)).not.toBeInTheDocument();
    expect(screen.getByLabelText(fields.llpin.label)).toBeInTheDocument();
  });

  it("skips without saving anything", async () => {
    const fetchMock = mockFetch(200, organization);
    const user = userEvent.setup();
    renderForm();

    // The form's own Skip button; the layout's top-bar one isn't rendered here.
    await user.click(screen.getByRole("button", { name: setup.skip }));

    expect(fetchMock).not.toHaveBeenCalled();
    expect(replace).toHaveBeenCalledWith("/dashboard");
  });

  it("saves only the filled-in fields, then continues", async () => {
    const fetchMock = mockFetch(200, organization);
    const user = userEvent.setup();
    renderForm();

    await user.type(screen.getByLabelText(fields.orgName.label), "Lantern Pictures");
    await user.click(screen.getByRole("radio", { name: fields.orgType.options.LLP }));
    await user.type(screen.getByLabelText(fields.llpin.label), "aab-1234");
    await user.click(screen.getByRole("button", { name: setup.submit }));

    await waitFor(() => expect(replace).toHaveBeenCalledWith("/dashboard"));
    expect(fetchMock).toHaveBeenCalledTimes(1);
    const [path, init] = fetchMock.mock.calls[0] ?? [];
    expect(path).toBe("/api/partner/organization");
    expect(JSON.parse(init.body)).toEqual({
      org_name: "Lantern Pictures",
      org_type: "LLP",
      llpin: "AAB-1234",
    });
  });

  it("shows a taken GSTIN on the GSTIN field", async () => {
    mockFetch(409, { error: "value already used by another organization: gstin", field: "gstin" });
    const user = userEvent.setup();
    renderForm();

    await user.type(screen.getByLabelText(fields.gstin.label), "27ABCDE1234F1Z5");
    await user.click(screen.getByRole("button", { name: setup.submit }));

    expect(
      await screen.findByText(organizationContent.errors.duplicate("GSTIN")),
    ).toBeInTheDocument();
    expect(screen.getByLabelText(fields.gstin.label)).toHaveAttribute("aria-invalid", "true");
    expect(replace).not.toHaveBeenCalled();
  });
});
