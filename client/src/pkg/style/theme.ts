import Aura from "@primeuix/themes/aura";
import { definePreset } from "@primeuix/themes";

const STEPS = [50, 100, 200, 300, 400, 500, 600, 700, 800, 900, 950] as const;

function palette(name: string): Record<number, string> {
    return Object.fromEntries(STEPS.map((step) => [step, `{${name}.${step}}`]));
}

export const GamerooPreset = definePreset(Aura, {
    primitive: {
        borderRadius: {
            none: "0",
            xs: "4px",
            sm: "6px",
            md: "8px",
            lg: "12px",
            xl: "16px",
        },
    },
    semantic: {
        primary: palette("yellow"),
        focusRing: { width: "2px", style: "solid", offset: "2px", color: "var(--accent)" },
        colorScheme: {
            light: {
                // White text fails contrast on yellow, so buttons use dark text.
                primary: {
                    color: "{primary.400}",
                    contrastColor: "{surface.950}",
                    hoverColor: "{primary.500}",
                    activeColor: "{primary.500}",
                },
                surface: { 0: "#ffffff", ...palette("stone") },
                formField: {
                    background: "{surface.0}",
                    borderColor: "{surface.200}",
                    hoverBorderColor: "{surface.400}",
                    focusBorderColor: "{primary.600}",
                },
                content: { borderColor: "{surface.200}" },
            },
            dark: {
                surface: { 0: "#ffffff", ...palette("stone") },
                formField: {
                    background: "{surface.950}",
                    borderColor: "{surface.700}",
                    hoverBorderColor: "{surface.500}",
                },
                content: { background: "{surface.900}", borderColor: "{surface.800}" },
                overlay: {
                    popover: { background: "{surface.900}", borderColor: "{surface.800}" },
                    modal: { background: "{surface.900}", borderColor: "{surface.800}" },
                    select: { background: "{surface.900}", borderColor: "{surface.800}" },
                },
            },
        },
    },
    components: {
        button: {
            root: { borderRadius: "{border.radius.lg}" },
            colorScheme: {
                light: {
                    outlined: { primary: { color: "{primary.700}" } },
                    text: { primary: { color: "{primary.700}" } },
                    link: { color: "{primary.700}", hoverColor: "{primary.700}", activeColor: "{primary.800}" },
                },
            },
        },
        panel: {
            header: { padding: "1.25rem 1.5rem 0.75rem" },
            content: { padding: "0.5rem 1.5rem 1.5rem" },
            title: { fontWeight: "600" },
        },
        datatable: {
            headerCell: { padding: "0.75rem 1rem" },
            bodyCell: { padding: "0.8rem 1rem" },
            columnTitle: { fontWeight: "500" },
            footer: { background: "transparent", borderWidth: "0", padding: "0.75rem 1rem" },
            colorScheme: {
                light: {
                    headerCell: { background: "transparent", color: "{surface.500}" },
                    header: { background: "transparent" },
                    row: { background: "transparent" },
                },
                dark: {
                    headerCell: { background: "transparent", color: "{surface.400}" },
                    header: { background: "transparent" },
                    row: { background: "transparent" },
                },
            },
        },
        paginator: {
            root: { background: "transparent", padding: "0" },
        },
        dialog: {
            header: { padding: "1.5rem 1.5rem 1rem" },
            content: { padding: "0 1.5rem 1.5rem" },
            title: { fontSize: "1.25rem", fontWeight: "600" },
        },
        drawer: {
            colorScheme: {
                dark: { root: { background: "{surface.900}" } },
            },
        },
        tooltip: {
            colorScheme: {
                light: { root: { background: "{surface.900}", color: "{surface.0}" } },
                dark: { root: { background: "{surface.100}", color: "{surface.950}" } },
            },
        },
    },
});
