import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useState } from "react";
import { describe, expect, it } from "vitest";

import { OtpInput } from "./otp-input";

const CODE_LENGTH = 6;
const getDigitLabel = (position: number, length: number) => `Digit ${position} of ${length}`;

function ControlledOtpInput({ onValue }: { onValue?: (value: string) => void }) {
  const [value, setValue] = useState("");
  return (
    <>
      <OtpInput
        length={CODE_LENGTH}
        value={value}
        onChange={(nextValue) => {
          setValue(nextValue);
          onValue?.(nextValue);
        }}
        getDigitLabel={getDigitLabel}
      />
      <output aria-label="value">{value}</output>
    </>
  );
}

const digitBox = (position: number) => screen.getByLabelText(getDigitLabel(position, CODE_LENGTH));

describe("OtpInput", () => {
  it("moves to the next box as digits are typed", async () => {
    const user = userEvent.setup();
    render(<ControlledOtpInput />);

    await user.click(digitBox(1));
    await user.keyboard("482");

    expect(screen.getByLabelText("value")).toHaveTextContent("482");
    expect(digitBox(4)).toHaveFocus();
  });

  it("fills every box from a pasted code", async () => {
    const user = userEvent.setup();
    render(<ControlledOtpInput />);

    await user.click(digitBox(1));
    await user.paste("482 916");

    expect(screen.getByLabelText("value")).toHaveTextContent("482916");
  });

  it("keeps later digits in place when a middle box is cleared", async () => {
    const user = userEvent.setup();
    render(<ControlledOtpInput />);

    await user.click(digitBox(1));
    await user.paste("482916");
    await user.click(digitBox(3));
    await user.keyboard("{Backspace}");

    expect(digitBox(3)).toHaveValue("");
    expect(digitBox(4)).toHaveValue("9");
  });

  it("ignores non-digit input", async () => {
    const user = userEvent.setup();
    render(<ControlledOtpInput />);

    await user.click(digitBox(1));
    await user.keyboard("a");

    expect(digitBox(1)).toHaveValue("");
  });
});
