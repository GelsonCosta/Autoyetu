---
name: Syntactic Dark
colors:
  surface: '#0b1326'
  surface-dim: '#0b1326'
  surface-bright: '#31394d'
  surface-container-lowest: '#060e20'
  surface-container-low: '#131b2e'
  surface-container: '#171f33'
  surface-container-high: '#222a3d'
  surface-container-highest: '#2d3449'
  on-surface: '#dae2fd'
  on-surface-variant: '#cbc3d7'
  inverse-surface: '#dae2fd'
  inverse-on-surface: '#283044'
  outline: '#958ea0'
  outline-variant: '#494454'
  surface-tint: '#d0bcff'
  primary: '#d0bcff'
  on-primary: '#3c0091'
  primary-container: '#a078ff'
  on-primary-container: '#340080'
  inverse-primary: '#6d3bd7'
  secondary: '#adc6ff'
  on-secondary: '#002e6a'
  secondary-container: '#0566d9'
  on-secondary-container: '#e6ecff'
  tertiary: '#4edea3'
  on-tertiary: '#003824'
  tertiary-container: '#00a572'
  on-tertiary-container: '#00311f'
  error: '#ffb4ab'
  on-error: '#690005'
  error-container: '#93000a'
  on-error-container: '#ffdad6'
  primary-fixed: '#e9ddff'
  primary-fixed-dim: '#d0bcff'
  on-primary-fixed: '#23005c'
  on-primary-fixed-variant: '#5516be'
  secondary-fixed: '#d8e2ff'
  secondary-fixed-dim: '#adc6ff'
  on-secondary-fixed: '#001a42'
  on-secondary-fixed-variant: '#004395'
  tertiary-fixed: '#6ffbbe'
  tertiary-fixed-dim: '#4edea3'
  on-tertiary-fixed: '#002113'
  on-tertiary-fixed-variant: '#005236'
  background: '#0b1326'
  on-background: '#dae2fd'
  surface-variant: '#2d3449'
typography:
  headline-lg:
    fontFamily: Inter
    fontSize: 24px
    fontWeight: '600'
    lineHeight: 32px
  headline-md:
    fontFamily: Inter
    fontSize: 18px
    fontWeight: '600'
    lineHeight: 24px
  body-md:
    fontFamily: Inter
    fontSize: 14px
    fontWeight: '400'
    lineHeight: 20px
  body-sm:
    fontFamily: Inter
    fontSize: 12px
    fontWeight: '400'
    lineHeight: 18px
  label-code:
    fontFamily: JetBrains Mono
    fontSize: 13px
    fontWeight: '500'
    lineHeight: 16px
    letterSpacing: -0.02em
  label-caps:
    fontFamily: Inter
    fontSize: 11px
    fontWeight: '700'
    lineHeight: 16px
    letterSpacing: 0.05em
rounded:
  sm: 0.125rem
  DEFAULT: 0.25rem
  md: 0.375rem
  lg: 0.5rem
  xl: 0.75rem
  full: 9999px
spacing:
  unit: 4px
  panel-padding: 16px
  element-gap: 12px
  input-height: 32px
  sidebar-width: 320px
---

## Brand & Style

The design system is engineered for technical precision and developer focus. It targets power users who manage complex logic, API integrations, and data flows. The aesthetic draws heavily from **Modern Minimalism** with **Developer-centric** accents, prioritizing clarity and functional density.

The emotional response should be one of "controlled power"—a quiet, high-performance environment where visual noise is suppressed to allow the logic of the workflow to stand out. It utilizes a dark-themed architecture with subtle depth to distinguish between the canvas and the configuration panels.

## Colors

The palette is rooted in a "Deep Space" neutral spectrum to reduce eye strain during long sessions.
- **Primary (Electric Violet):** Used for primary actions, node selection states, and active logic paths.
- **Secondary (Technical Blue):** Used for informational accents, data links, and secondary interactive elements.
- **Tertiary (Success Green):** Reserved for successful execution states and active triggers.
- **Neutral Surface:** A deep Navy-Gray (#0F172A) serves as the foundation, with elevated surfaces using slightly lighter increments (#1E293B and #334155).
- **Accents:** Use low-opacity tints of the primary color (10-15%) for hover states and subtle background highlights.

## Typography

The system uses a dual-font approach. **Inter** provides high legibility for UI labels, navigation, and settings descriptions. **JetBrains Mono** is utilized for any data-driven content, including variable keys, JSON snippets, expression editors, and input mapping.

- **Scale:** Keep sizes compact to support information-dense layouts. 
- **Hierarchy:** Use uppercase tracking for `label-caps` to denote section headers within node panels.
- **Contrast:** Ensure body text uses a high-contrast off-white (#F1F5F9) against dark backgrounds for maximum readability.

## Layout & Spacing

The layout follows a **Fixed-Fluid hybrid** model. The node configuration panel is a fixed-width drawer (320px - 400px) that slides over a fluid infinite canvas.

- **Grid:** A 4px baseline grid ensures tight alignment of technical components.
- **Density:** High density is preferred. Vertical spacing between form fields should be kept to 12px or 16px to minimize scrolling.
- **Panels:** Settings are grouped into collapsible sections. Use consistent 16px internal padding for all containers.
- **Mobile:** On small screens, the configuration panel expands to fill 100% of the viewport width.

## Elevation & Depth

This design system uses **Tonal Layering** combined with **Low-contrast outlines**.

- **Level 0 (Canvas):** The darkest background (#020617).
- **Level 1 (Panels):** Elevated surface (#0F172A) with a 1px border (#1E293B).
- **Level 2 (Inputs/Cards):** Slightly lighter surface (#1E293B) to create a recessed or interactive feel.
- **Shadows:** Use a single, highly diffused "Ambient Glow" for active nodes: `0 0 20px 0 rgba(139, 92, 246, 0.15)`. Avoid heavy black shadows; use color-tinted shadows to maintain the technical, illuminated look.

## Shapes

The shape language is **Soft** but disciplined. 
- Standard UI components (buttons, inputs) use a **4px (0.25rem)** radius.
- Large containers and node cards use an **8px (0.5rem)** radius.
- This creates a modern, slightly rounded feel without appearing "bubbly," maintaining the professional, technical aesthetic.

## Components

### Buttons & Controls
- **Primary Button:** Solid primary color with white text. Subtle 1px top-light border for a slightly tactile feel.
- **Secondary/Ghost:** Transparent background with a 1px border (#334155).
- **Toggle Switches:** Small, pill-shaped. Active state uses the primary violet; inactive uses a muted gray-blue.

### Input Fields
- **Monospace Inputs:** For data mapping, inputs use JetBrains Mono.
- **Visual Feedback:** 1px border that glows primary violet on focus.

### Tabs
- **Sleek Tabs:** Underline style for top-level navigation within panels. The active tab has a 2px primary color underline and a slightly brighter text color.

### Code Editor
- Embedded editors should use a matching dark theme (e.g., a custom variant of Dracula or Monokai) that aligns with the system's deep purple and blue palette.

### Node Connectors
- Inputs and outputs are represented by small circles on the edges of cards. Use Secondary Blue for data inputs and Tertiary Green for triggers.