# Design System: Cyanide Glass / The Kinetic Ether

## Theme
- **Color Mode**: Dark
- **Headline Font**: Space Grotesk
- **Body Font**: Inter
- **Code Font**: JetBrains Mono (for terminal/CLI blocks)
- **Roundness**: 4px base
- **Primary Color**: #00f2ff (cyan)
- **Color Variant**: Vibrant

## Implementation Note
The Stitch-generated landing page uses a violet accent palette (#8b5cf6) with lime (#a3e635) instead of the design system's cyan. This is intentional for the landing page's visual identity — the violet gives a premium, modern SaaS feel while the product itself uses cyan.

## Landing Page Palette (from generated HTML)
- `--bg-deep`: #0a050f (page background)
- `--bg-charcoal`: #150d1a (panel backgrounds)
- `--border-subtle`: rgba(255, 255, 255, 0.08)
- `--accent-violet`: #8b5cf6 (primary accent)
- `--accent-lime`: #a3e635 (secondary accent)
- `--text-secondary`: #94a3b8 (body text)

## Surface Philosophy
- **No-Line Rule**: No standard 1px borders for layout. Use tonal shifts and luminous edges.
- **Glass Containers**: surface_container at 60-70% opacity with backdrop-blur: 12-16px
- **Physical Stack**: Deeper surfaces are darker, closer surfaces are lighter and more glassy

## Typography
- **Display/Headlines**: Space Grotesk (futuristic, geometric)
- **Body/UI**: Inter (legible at small scales)
- **Code/Terminal**: JetBrains Mono (increased x-height for syntax)

## Key Components
- **Terminal Cards**: Dark bg with window controls, gradient top-border
- **Primary Button**: Gradient fill, no border
- **Ghost Button**: Text only, hover glow
- **Code Blocks**: Pure black bg (#000000), syntax colored

## Named Colors (full palette)
- background: #0e0e0e
- surface: #0e0e0e
- surface_container: #1a1a1a
- surface_container_low: #131313
- surface_container_high: #20201f
- surface_container_highest: #262626
- surface_container_lowest: #000000
- primary: #99f7ff
- primary_container: #00f1fe
- secondary: #00e0fe
- tertiary: #6fb5ff
- on_surface: #ffffff
- on_surface_variant: #adaaaa
- outline: #767575
- outline_variant: #484847
