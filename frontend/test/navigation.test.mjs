import assert from "node:assert/strict";
import { test } from "vitest";
import {
  activeNavigationSection,
  parseRouteId,
  returnPathFrom,
  signInDestination
} from "../src/shared/lib/navigation.ts";

test("only positive whole numbers are ids", () => {
  for (const value of ["abc", "0", "-1", "1.5", "1e3", "", " 1", undefined, "99999999999999999999"])
    assert.equal(parseRouteId(value), null, String(value));
  assert.equal(parseRouteId("42"), 42);
});

test("the way back after signing in stays on the site and keeps parameters", () => {
  assert.equal(returnPathFrom({ from: "/projects/1/tasks/2?tab=notes#top" }), "/projects/1/tasks/2?tab=notes#top");
  for (const from of [
    "//evil.example",
    "/\\evil.example",
    "https://evil.example",
    "javascript:alert(1)",
    "/login",
    "/login?x=1",
    "/register",
    "",
    5,
    undefined
  ])
    assert.equal(returnPathFrom({ from }), null, String(from));
  assert.equal(returnPathFrom(null), null);
});

test("signing in leads back to the page the person came from, otherwise home", () => {
  assert.equal(signInDestination({ from: "/projects?tab=open" }), "/projects?tab=open");
  assert.equal(signInDestination({ from: "https://other.example/projects" }), "/");
  assert.equal(signInDestination(null), "/");
});

test("the deepest matching section is active and exact sections match only themselves", () => {
  const items = [
    { section: "home", to: "/", exact: true },
    { section: "projects", to: "/projects" },
    { section: "none", to: null }
  ];
  assert.equal(activeNavigationSection("/", items), "home");
  assert.equal(activeNavigationSection("/projects/12", items), "projects");
  assert.equal(activeNavigationSection("/projectsy", items), null);
  assert.equal(activeNavigationSection("/profile", items), null);
});
