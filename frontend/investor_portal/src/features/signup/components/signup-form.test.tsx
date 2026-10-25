import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";

import { signupContent } from "../content";
import { SignupForm } from "./signup-form";

vi.mock("next/navigation", () => ({ useRouter: () => ({ replace: vi.fn() }) }));

const { validation } = signupContent;

function renderSignupForm() {
  const queryClient = new QueryClient({ defaultOptions: { mutations: { retry: false } } });
  return render(
    <QueryClientProvider client={queryClient}>
      <SignupForm phoneNumber="+919876543210" />
    </QueryClientProvider>,
  );
}

describe("SignupForm", () => {
  it("shows the verified number and asks only for a name and consent", () => {
    renderSignupForm();

    expect(screen.getByText(signupContent.verifiedPhone("+91 98765 43210"))).toBeInTheDocument();
    expect(screen.getByLabelText(signupContent.firstNameLabel)).toBeInTheDocument();
    expect(screen.getByLabelText(signupContent.lastNameLabel)).toBeInTheDocument();
    expect(screen.getAllByRole("checkbox")).toHaveLength(1);
  });

  it("explains every missing field on submit", async () => {
    const user = userEvent.setup();
    renderSignupForm();

    await user.click(screen.getByRole("button", { name: signupContent.submit }));

    expect(await screen.findByText(validation.firstNameRequired)).toBeInTheDocument();
    expect(screen.getByText(validation.lastNameRequired)).toBeInTheDocument();
    expect(screen.getByText(validation.consentRequired)).toBeInTheDocument();
    expect(screen.getByLabelText(signupContent.firstNameLabel)).toHaveAttribute(
      "aria-invalid",
      "true",
    );
  });
});
