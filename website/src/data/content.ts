export const siteTitle = "Omarchy Sync";

export const navLinks = [
  { label: "Features", href: "#features" },
  { label: "Documentation", href: "#docs" },
  { label: "Changelog", href: "#changelog" },
];

export const heroBadge = "v2.4.0 Now Available";

export const heroHeadline = "Sync your intent,\nnot just your state.";

export const heroSubtitle =
  "A streamlined synchronization engine for Hyprland, Waybar, and modern toolchains. Effortlessly bridge the gap between local configuration and global intent.";

export const installCommand = "curl -sS https://sync.omarchy.sh | sh";

export const codePreview = {
  filename: "config/sync.yaml",
  lines: [
    { key: "engine", value: "atomic_sync", keyColor: "violet" as const },
    { key: "profiles", value: "", keyColor: "violet" as const },
    { indent: 1, label: "- workstation:", color: "lime" as const },
    { indent: 2, text: "targets: [hyprland, waybar, nvim]" },
    { indent: 2, text: "hooks: post_sync_reload" },
    { indent: 1, label: "- remote:", color: "lime" as const, marginTop: true },
    { indent: 2, text: "mode: headless" },
    { indent: 2, text: "transport: ssh_multiplex" },
  ],
  comment: "// Auto-reloading active",
  status: { icon: "\u2713", text: "Upstream synchronized (0.12s)" },
};

export interface IntegrationCard {
  icon: string;
  title: string;
  description: string;
  tags?: string[];
  span: 8 | 4;
  hoverColor: "violet" | "lime" | "white";
  iconBgColor: "violet" | "lime" | "white";
  tools?: string[];
}

export const integrations: IntegrationCard[] = [
  {
    icon: "auto_awesome_motion",
    title: "Hyprland & Wayland",
    description:
      "Manage complex workspace layouts and monitor configurations across multiple machines without breaking your session. Atomic updates ensure zero downtime.",
    tags: ["#workspace-sync", "#monitors", "#gestures"],
    span: 8,
    hoverColor: "violet",
    iconBgColor: "violet",
  },
  {
    icon: "code",
    title: "Neovim",
    description:
      "Sync plugins, LSPs, and custom Lua configs with perfect parity.",
    span: 4,
    hoverColor: "lime",
    iconBgColor: "lime",
  },
  {
    icon: "terminal",
    title: "Shell & Aliases",
    description: "Consistent aliases and env vars across Zsh and Fish.",
    span: 4,
    hoverColor: "violet",
    iconBgColor: "violet",
  },
  {
    icon: "settings_input_component",
    title: "Developer Toolchain",
    description:
      "From Docker to Git global settings, unify your entire development environment with a single source of truth.",
    span: 8,
    hoverColor: "white",
    iconBgColor: "white",
    tools: ["Git", "SSH", "ENV", "TMUX"],
  },
];

export const architectureHeading = "Architecture";
export const architectureDescription =
  "An intent-driven synchronization loop designed for safety, performance, and cross-platform reliability.";

export interface ArchNode {
  icon: string;
  label: string;
  highlight?: boolean;
  size: "normal" | "large";
}

export const architectureNodes: ArchNode[] = [
  { icon: "laptop_mac", label: "Local Machine", size: "normal" },
  { icon: "hub", label: "Central Vault", highlight: true, size: "large" },
  { icon: "dns", label: "Remote Cluster", size: "normal" },
];

export const architectureLinks = [
  { label: "OMSYNC_LINK", color: "violet" as const },
  { label: "DELTA_PULL", color: "lime" as const },
];

export const commandPaletteHeading = "Command Palette";
export const commandPaletteSubtitle = "A minimalist CLI designed for speed.";

export interface CliExample {
  title: string;
  command: string;
  output: { text: string; highlight?: string; highlightColor?: "lime" | "violet" }[];
}

export const cliExamples: CliExample[] = [
  {
    title: "OMSYNC STATUS",
    command: "$ omsync status",
    output: [
      {
        text: "> Scanning .config/hypr ... ",
        highlight: "Clean",
        highlightColor: "lime",
      },
      {
        text: "> Checking remote origin ... ",
        highlight: "1 Delta",
        highlightColor: "violet",
      },
    ],
  },
  {
    title: "OMSYNC PUSH",
    command: '$ omsync push "Updated keybinds"',
    output: [
      { text: "> Encrypting payload..." },
      { text: "> Pushed to main (0x8f2a1b)" },
    ],
  },
];

export const ctaHeading = "Ready to streamline your workflow?";
export const ctaSubtitle =
  "Join the hundreds of developers orchestrating their environments with Omarchy Sync.";

export const footerTagline =
  "Precision configuration management for the modern engineer.";
export const footerLinks = [
  { label: "Privacy", href: "#" },
  { label: "Terms", href: "#" },
  { label: "Security", href: "#" },
  { label: "Twitter", href: "#" },
  { label: "GitHub", href: "#" },
];
export const footerCopyright = "\u00a9 2024 OMARCHY_SYNC.STABLE";
