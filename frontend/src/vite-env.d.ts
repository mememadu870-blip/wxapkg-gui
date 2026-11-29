/// <reference types="vite/client" />

declare module '*.vue' {
    import type {DefineComponent} from 'vue'
    const component: DefineComponent<{}, {}, any>
    export default component
}

interface Window {
    runtime: {
        EventsOn(eventName: string, callback: (data: unknown) => void): void;
        EventsOff(eventName: string): void;
        EventsEmit(eventName: string, data?: unknown): void;
    };
}
