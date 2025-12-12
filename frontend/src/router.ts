import { createRouter } from "sv-router";
import TestPage from "./pages/TestPage.svelte";
import MainPage from "./pages/MainPage.svelte";
import ActualTest from "./pages/ActualTest.svelte";

export const { p, navigate, isActive, route } = createRouter({
  "/": MainPage,
  "/tests": TestPage,
  "/two-tests": ActualTest,
});
