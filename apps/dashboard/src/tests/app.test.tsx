import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import React from "react";

function Shell() {
  return <h1>Distributed URL intelligence</h1>;
}

describe("dashboard shell", () => {
  it("renders the product workspace heading", () => {
    render(<Shell />);

    expect(screen.getByText("Distributed URL intelligence")).toBeTruthy();
  });
});
