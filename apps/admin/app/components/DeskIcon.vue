<script setup lang="ts">
defineProps<{name:string}>()
const paths: Record<string,string> = {
 Dashboard:'M3 3h7v10H3z M14 3h7v6h-7z M3 17h7v4H3z M14 13h7v8h-7z',
 Games:'M8 6h8c3 0 4 2 5 7l1 5q-1 4-5 0l-2-2H9l-2 2q-4 4-5 0l1-5q1-7 5-7Z M6 11h4m-2-2v4m7-1h.1m2-2h.1',
 Studios:'M3 21h18M5 21V5l10-2v18M15 9h4v12M9 8h2m-2 4h2m-2 4h2',
 Releases:'m12 2 9 5-9 5-9-5z M3 7v10l9 5 9-5V7M12 12v10',
 Operators:'M3 21h18M5 21V5h14v16M9 9h1m4 0h1m-6 4h1m4 0h1m-5 8v-4h4v4',
 Assignments:'M9 5h11v16H4V5h3m2-2h6v4H9z M8 13l3 3 5-5',
 Launch:'M6 4v16l14-8z',
 Rounds:'M3 11a9 9 0 1 1 2 7M3 5v6h6m3-4v5l3 2',
 Transactions:'M3 7h17l-4-4M21 17H4l4 4',
 Reconciliation:'M4 3h16v18H4z M8 8h8m-8 6 3 3 5-5',
 Refunds:'M4 3v6h6M4 9a9 9 0 1 1 0 7m5-4h6',
 Reports:'M3 3v18h18M8 16v-5m5 5V6m5 10V9',
 Performance:'M3 18A10 10 0 1 1 21 18H3z M12 14l5-6M6 12h1m5-6v1',
 'Users & Roles':'M15 20v-1a6 6 0 0 0-12 0v1M13 7a4 4 0 1 1-8 0 4 4 0 1 1 8 0M16 4q6 3 0 6m1 4q4 1 4 6',
 'API Keys':'M13 14a6 6 0 1 0-3-3L3 18v3h4v-3h3v-2z M16 7h.1',
 'Audit log':'M6 3h12v18H6z M10 8h4m-4 4h4m-4 4h2',
 Settings:'M3 6h5m5 0h8M3 17h11m5 0h2M8 4h5v4H8zM14 15h5v4h-5z',
 down:'m6 9 6 6 6-6',right:'m9 6 6 6-6 6',back:'M20 12H4m6-6-6 6 6 6',
 refresh:'M20 5v6h-6m6 0a8 8 0 1 0-1 6',menu:'M3 5h18M3 12h18M3 19h18',
 exit:'M10 3H4v18h6m-1-9h12m-5-5 5 5-5 5'
}
</script>
<template>
  <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path :d="paths[name]"/></svg>
</template>
