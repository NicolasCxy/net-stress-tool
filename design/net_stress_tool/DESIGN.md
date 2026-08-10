---
name: Net Stress Tool
colors:
  surface: '#101419'
  surface-dim: '#101419'
  surface-bright: '#36393f'
  surface-container-lowest: '#0b0e14'
  surface-container-low: '#181c21'
  surface-container: '#1c2025'
  surface-container-high: '#272a30'
  surface-container-highest: '#32353b'
  on-surface: '#e0e2ea'
  on-surface-variant: '#c0c7d4'
  inverse-surface: '#e0e2ea'
  inverse-on-surface: '#2d3136'
  outline: '#8b919d'
  outline-variant: '#414752'
  surface-tint: '#a2c9ff'
  primary: '#a2c9ff'
  on-primary: '#00315c'
  primary-container: '#58a6ff'
  on-primary-container: '#003a6b'
  inverse-primary: '#0060aa'
  secondary: '#c1c7d0'
  on-secondary: '#2b3138'
  secondary-container: '#41474f'
  on-secondary-container: '#b0b5be'
  tertiary: '#ffba42'
  on-tertiary: '#432c00'
  tertiary-container: '#da9600'
  on-tertiary-container: '#4f3400'
  error: '#ffb4ab'
  on-error: '#690005'
  error-container: '#93000a'
  on-error-container: '#ffdad6'
  primary-fixed: '#d3e4ff'
  primary-fixed-dim: '#a2c9ff'
  on-primary-fixed: '#001c38'
  on-primary-fixed-variant: '#004882'
  secondary-fixed: '#dde3ec'
  secondary-fixed-dim: '#c1c7d0'
  on-secondary-fixed: '#161c23'
  on-secondary-fixed-variant: '#41474f'
  tertiary-fixed: '#ffddaf'
  tertiary-fixed-dim: '#ffba42'
  on-tertiary-fixed: '#281800'
  on-tertiary-fixed-variant: '#614000'
  background: '#101419'
  on-background: '#e0e2ea'
  surface-variant: '#32353b'
typography:
  display-lg:
    fontFamily: Inter
    fontSize: 32px
    fontWeight: '700'
    lineHeight: 40px
    letterSpacing: -0.02em
  headline-md:
    fontFamily: Inter
    fontSize: 24px
    fontWeight: '600'
    lineHeight: 32px
    letterSpacing: -0.01em
  title-sm:
    fontFamily: Inter
    fontSize: 18px
    fontWeight: '600'
    lineHeight: 28px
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
  label-mono:
    fontFamily: JetBrains Mono
    fontSize: 12px
    fontWeight: '500'
    lineHeight: 16px
    letterSpacing: 0.02em
  label-bold:
    fontFamily: Inter
    fontSize: 12px
    fontWeight: '600'
    lineHeight: 16px
rounded:
  sm: 0.25rem
  DEFAULT: 0.5rem
  md: 0.75rem
  lg: 1rem
  xl: 1.5rem
  full: 9999px
spacing:
  unit: 4px
  xs: 4px
  sm: 8px
  md: 16px
  lg: 24px
  xl: 32px
  container-margin: 24px
  gutter: 16px
---

## Brand & Style

The design system is engineered for technical precision and high-performance monitoring. It targets DevOps engineers and SREs who require a focused, low-fatigue environment for stress testing infrastructure.

The aesthetic follows a **Modern Corporate** style, drawing heavily from developer-centric platforms. It prioritizes clarity over decoration, utilizing a monochromatic foundation punctuated by high-signal functional colors. The interface should feel like a sophisticated instrument—utilitarian, responsive, and robust. Heavy emphasis is placed on information density, structural alignment, and clear visual hierarchy to ensure that critical metrics remain the focal point during intense testing cycles.

## Colors

The palette is strictly optimized for a professional dark mode experience. 

- **Primary & Neutral**: The background uses a deep navy-black to provide maximum contrast for text. The primary accent blue is reserved for call-to-action elements, focus states, and active indicators.
- **Surface & Borders**: Depth is communicated through subtle shifts in gray. Surfaces are slightly lighter than the background, while borders act as the primary structural dividers to maintain a clean grid.
- **Functional Colors**: Success, Warning, and Danger colors are calibrated for high visibility against the dark background, used exclusively for status badges, live logs, and error states in the stress testing workflow.

## Typography

This design system utilizes **Inter** for all UI elements to ensure maximum legibility at small sizes. For technical data, logs, and HTTP headers, **JetBrains Mono** is employed to maintain character alignment and a developer-friendly feel.

- **Headlines**: Use semibold weights with slight negative letter-spacing for a modern, compact look.
- **Body**: Standardized at 14px for optimal density in data-heavy views.
- **Monospace Labels**: Used for status codes, IP addresses, and throughput metrics to distinguish raw data from UI labels.

## Layout & Spacing

The layout follows a **Fixed Grid** philosophy for the primary sidebar and navigation, while the main dashboard area utilizes a **Fluid Grid** to maximize metric visibility on ultra-wide displays.

- **Rhythm**: A strict 4px/8px baseline grid ensures consistent vertical rhythm.
- **Desktop Layout**: A 280px fixed sidebar for configuration, with a multi-pane main view for real-time charts.
- **Padding**: Large containers (cards) use 24px internal padding; interactive toolbars and input groups use 8px–12px padding to maintain a compact, tool-like feel.

## Elevation & Depth

This design system avoids traditional shadows in favor of **Tonal Layers** and **Low-Contrast Outlines**.

- **Level 0 (Background)**: The base #0f1117 layer.
- **Level 1 (Panels)**: Surface #161b22 with a 1px border (#30363d). Used for primary content sections.
- **Level 2 (Overlays)**: Used for tooltips and dropdowns. These feature a slightly lighter border and a very subtle 10% opacity black shadow to provide a hint of separation from the main panels.
- **Focus States**: Active inputs and selected cards use a 1px glow or solid border of the primary blue (#58a6ff) to signify interaction.

## Shapes

The shape language is structured and professional.
- **Cards & Panels**: 8px (rounded-lg) creates a soft but distinct frame for major content blocks.
- **Interactive Elements**: 6px (rounded-md) for buttons and input fields to differentiate them from the larger structural containers.
- **Badges**: Fully pill-shaped (rounded-full) for status indicators to make them instantly recognizable as non-interactive status markers.

## Components

### Status Badges
- **Idle**: Neutral background (#30363d), secondary text.
- **Running**: Primary blue background (#58a6ff) at 15% opacity, solid blue text. Pulsing dot animation recommended.
- **Stopped**: Warning yellow text with a transparent background and subtle border.
- **Completed**: Success green background at 15% opacity, solid green text.

### Buttons
- **Primary**: Solid #58a6ff with white text. 
- **Secondary**: Transparent background, 1px border (#30363d), #e1e4e8 text. Hover state shifts background to #30363d.

### Inputs
- **Background**: #0d1117 (darker than cards) to indicate "well" behavior.
- **Border**: #30363d, turning primary blue on focus.
- **Labels**: Use `label-bold` (uppercase, 12px) positioned above the input field.

### Data Visualization Containers
- Dedicated cards for ECharts should have a transparent background to blend with the surface, using the #30363d border for structure.
- Grid lines within charts should use a very faint #21262d to remain unobtrusive.

### Tab Navigation
- Underline style: Active tab has a 2px bottom border in primary blue.
- Inactive tabs use secondary text and no border, shifting to primary text on hover.