import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";

import { ChoiceChipGroup } from "./choice-chip-group";

const options = [
  { value: "LLP", label: "LLP" },
  { value: "PARTNERSHIP", label: "Partnership" },
] as const;

describe("ChoiceChipGroup", () => {
  it("is a radio group that reports the chosen value", async () => {
    const handleValueChange = vi.fn();
    render(
      <ChoiceChipGroup
        legend="Organization type"
        name="orgType"
        options={options}
        value=""
        onValueChange={handleValueChange}
      />,
    );

    expect(screen.getByRole("group", { name: "Organization type" })).toBeInTheDocument();
    await userEvent.click(screen.getByRole("radio", { name: "Partnership" }));
    expect(handleValueChange).toHaveBeenCalledWith("PARTNERSHIP");
  });

  it("marks the selected option as checked", () => {
    render(
      <ChoiceChipGroup
        legend="Organization type"
        name="orgType"
        options={options}
        value="LLP"
        onValueChange={() => {}}
      />,
    );
    expect(screen.getByRole("radio", { name: "LLP" })).toBeChecked();
  });
});
