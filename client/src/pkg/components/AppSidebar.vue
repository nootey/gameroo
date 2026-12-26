<script setup lang="ts">
import { computed, ref } from "vue";
import { storeToRefs } from "pinia";
import { useConfirm } from "primevue/useconfirm";
import { useAuthStore } from "../stores/auth_store.ts";
import { useThemeStore } from "../stores/theme_store.ts";
import { useToastStore } from "../stores/toast_store.ts";
import BrandMark from "./BrandMark.vue";
import type { MenuItem } from "primevue/menuitem";

interface NavLink {
    name: string;
    label: string;
    icon: string;
}

const NAV_LINKS: NavLink[] = [
    { name: "dashboard", label: "Dashboard", icon: "pi pi-chart-bar" },
    { name: "shelf", label: "Shelf", icon: "pi pi-th-large" },
];

const authStore = useAuthStore();
const themeStore = useThemeStore();
const toastStore = useToastStore();
const { user } = storeToRefs(authStore);
const confirm = useConfirm();

const darkMode = computed<boolean>({
    get: () => themeStore.isDark,
    set: (value) => themeStore.setTheme(value ? "dark" : "light"),
});

const menuRef = ref<{ toggle: (event: Event) => void } | null>(null);

const menuItems: MenuItem[] = [{ label: "Sign out", icon: "pi pi-sign-out", command: signOut }];

const initials = computed<string>(() =>
    (user.value?.display_name ?? "")
        .split(" ")
        .filter(Boolean)
        .map((part) => part[0])
        .slice(0, 2)
        .join("")
        .toUpperCase(),
);

function toggleMenu(event: Event): void {
    menuRef.value?.toggle(event);
}

async function logout(): Promise<void> {
    try {
        await authStore.logoutUser();
    } catch (error) {
        toastStore.errorResponseToast(error);
    }
}

function signOut(): void {
    confirm.require({
        header: "Sign out",
        message: "Do you want to sign out?",
        rejectProps: { label: "Cancel" },
        acceptProps: { label: "Sign out", severity: "danger" },
        accept: logout,
    });
}
</script>

<template>
    <div class="flex items-center justify-between gap-4 px-4 py-3 lg:flex-col lg:items-stretch lg:px-3 lg:py-5">
        <router-link to="/" class="no-underline lg:px-2" aria-label="Gameroo home">
            <BrandMark />
        </router-link>

        <nav class="flex flex-1 justify-end gap-1 lg:flex-col lg:justify-start lg:pt-4" aria-label="Main">
            <Button
                v-for="link in NAV_LINKS"
                :key="link.name"
                as="router-link"
                :to="{ name: link.name }"
                :icon="link.icon"
                :label="link.label"
                :aria-label="link.label"
                :pt="{ label: { class: 'hidden sm:inline' } }"
                text
                severity="secondary"
                class="justify-start no-underline aria-[current=page]:bg-accent-soft aria-[current=page]:text-accent"
            />
        </nav>

        <Button
            text
            severity="secondary"
            class="gap-2 p-1 lg:justify-start lg:rounded-xl lg:p-2"
            aria-haspopup="true"
            aria-controls="account-menu"
            aria-label="Account menu"
            @click="toggleMenu"
        >
            <Avatar :label="initials" class="rounded-lg bg-accent-soft text-xs font-semibold text-accent" />
            <span class="hidden min-w-0 flex-1 truncate text-left text-sm font-medium text-fg lg:block">
                {{ user?.display_name }}
            </span>
            <!-- The icon font sets display on .pi, so hidden goes on a wrapper. -->
            <span class="hidden lg:block"><i class="pi pi-chevron-up text-xs text-fg-muted" /></span>
        </Button>

        <Menu id="account-menu" ref="menuRef" :model="menuItems" popup class="w-54">
            <template #start>
                <div class="flex flex-col gap-0.5 border-b border-edge px-3 py-3">
                    <span class="truncate font-medium text-fg">{{ user?.display_name }}</span>
                    <span class="truncate text-xs text-fg-muted">{{ user?.email }}</span>
                </div>
                <label
                    for="dark-mode-switch"
                    class="flex h-11 cursor-pointer items-center justify-between gap-3 border-b border-edge px-3 text-sm text-fg"
                >
                    <span class="flex items-center gap-3">
                        <i class="pi pi-moon text-sm text-fg-muted" />
                        Dark mode
                    </span>
                    <ToggleSwitch v-model="darkMode" input-id="dark-mode-switch" />
                </label>
            </template>
        </Menu>
    </div>
</template>
