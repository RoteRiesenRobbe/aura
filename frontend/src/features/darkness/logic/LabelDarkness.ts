/**
 * Whether an atmosphere's darkness at a point swallows the labels drawn above
 * the darkness layer there: names, the E badge, quest marks, floating numbers.
 *
 * Labels are as visible as the token (plan-playtest-round-2.md R7, F24): only
 * full darkness hides the token, so only full darkness hides its labels. Partial
 * darkness (Gloom, Canopy) dims the token but leaves it readable. The authored
 * dark circles follow the same rule (DarknessOverlay: their authored radius is
 * the fully black core).
 */
export function swallowsLabels(darkness: number): boolean {
    return darkness >= 1;
}
