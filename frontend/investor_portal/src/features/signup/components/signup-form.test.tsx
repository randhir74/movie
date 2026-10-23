import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";

import { authContent } from "../content";
import { SignupForm } from "./signup-form";

vi.mock("next/navigation", () => ({ useRouter: () => ({ replace: vi.fn() }) }));

const { signup, validation } = authContent;

function renderSignupForm() {
  const queryClient = new QueryClient({ defaultOptions: { mutations: { retry: false } } });
  return render(
    <QueryClientProvider client={queryClient}>
      <SignupForm phoneNumber="+919876543210" />
    </QueryClientProvider>,
  );
}

describe("SignupForm", () => {
  it("shows the verified number and pre-selects investing", () => {
    renderSignupForm();

    expect(screen.getByText(signup.verifiedPhone("+91 98765 43210"))).toBeInTheDocument();
    expect(
      screen.getByRole("checkbox", { name: new RegExp(signup.intents.invest.title) }),
    ).toBeChecked();
    expect(
      screen.getByRole("checkbox", { name: new RegExp(signup.intents.raise.title) }),
    ).not.toBeChecked();
  });

  it("explains every missing field on submit", async () => {
    const user = userEvent.setup();
    renderSignupForm();

    await user.click(
      screen.getByRole("checkbox", { name: new RegExp(signup.intents.invest.title) }),
    );
    await user.click(screen.getByRole("button", { name: signup.submit }));

    expect(await screen.findByText(validation.firstNameRequired)).toBeInTheDocument();
    expect(screen.getByText(validation.lastNameRequired)).toBeInTheDocument();
    expect(screen.getByText(validation.intentRequired)).toBeInTheDocument();
    expect(screen.getByText(validation.consentRequired)).toBeInTheDocument();
    expect(screen.getByLabelText(signup.firstNameLabel)).toHaveAttribute("aria-invalid", "true");
  });
});
