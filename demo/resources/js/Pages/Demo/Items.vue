<script setup>
import { computed, ref } from 'vue';
import { Deferred, Link, router, useForm, usePage } from '@inertiajs/vue3';

const props = defineProps({
    lane: String,
    base: String,
    items: Array,
    total: Number,
    server_time: String,
    stats: Object,
    served_ms: Number,
    old: Object,
    auth: Object,
    errors: Object,
});
const page = usePage();
const form = useForm({ name: props.old?.name ?? '', qty: props.old?.qty ?? 1 });
const roundTrip = ref(null);
const reloads = ref(0);
const lanes = [
    ['php', '/lane/php/inertia'],
    ['rust', '/lane/rust/inertia'],
    ['go', '/lane/go/inertia'],
];
const flash = computed(() => page.flash?.toast);

function submit() {
    const t = performance.now();
    form.post(`${props.base}/items`, { onFinish: () => (roundTrip.value = Math.round(performance.now() - t)) });
}
function partial() {
    const t = performance.now();
    reloads.value++;
    router.reload({ only: ['server_time'], onFinish: () => (roundTrip.value = Math.round(performance.now() - t)) });
}
</script>

<template>
    <main class="wrap">
        <div class="banner" :data-lane="lane" role="status">
            answered by the <b>{{ lane }}</b> lane
            <span class="mut">handler {{ served_ms.toFixed(2) }} ms<template v-if="roundTrip !== null"> · browser round trip {{ roundTrip }} ms</template></span>
        </div>
        <nav class="lanes" aria-label="Lane">
            <Link v-for="[l, href] in lanes" :key="l" :href="href" :class="{ on: l === lane }">{{ l }}</Link>
            <span class="mut">same page, same props, three servers</span>
        </nav>

        <p class="mut">
            <template v-if="auth.user">signed in as <b>{{ auth.user.email }}</b></template>
            <template v-else>guest (<a href="/login">log in</a> to see <code>auth.user</code> from the shared session)</template>
        </p>

        <div v-if="flash" class="toast" role="status">{{ flash }}</div>

        <form @submit.prevent="submit" novalidate>
            <label>Name <input v-model="form.name" :aria-invalid="!!errors.name" autocomplete="off" /></label>
            <p v-if="errors.name" class="err">{{ errors.name }}</p>
            <label>Qty <input v-model="form.qty" type="number" :aria-invalid="!!errors.qty" /></label>
            <p v-if="errors.qty" class="err">{{ errors.qty }}</p>
            <button :disabled="form.processing">Add item</button>
        </form>

        <h2>Items <span class="mut">({{ total }}, shared through Redis by all three lanes)</span></h2>
        <ul>
            <li v-for="i in items" :key="i.id">{{ i.name }} × {{ i.qty }} <span class="mut">added by {{ i.lane }}</span></li>
            <li v-if="!items.length" class="mut">nothing yet</li>
        </ul>

        <h2>Partial reload</h2>
        <p>
            <button @click="partial" type="button">reload only <code>server_time</code></button>
            <span class="mut"> {{ reloads }}× · </span><code>{{ server_time }}</code>
        </p>

        <h2>Deferred prop</h2>
        <Deferred data="stats">
            <template #fallback><p class="mut">loading stats…</p></template>
            <p>items added per lane: <code>{{ JSON.stringify(stats.by_lane) }}</code></p>
        </Deferred>
    </main>
</template>

<style scoped>
.wrap { font: 15px/1.5 ui-monospace, SFMono-Regular, Menlo, monospace; max-width: 44rem; margin: 2rem auto; padding: 0 1rem; color: #e6e6e6; }
:global(body) { background: #0e1013; }
.banner { padding: .6rem .9rem; border-radius: 6px; background: #1b2a1f; border: 1px solid #2f6b3d; }
.banner[data-lane='rust'] { background: #2a1d17; border-color: #b7410e; }
.banner[data-lane='go'] { background: #14262b; border-color: #00add8; }
.mut { color: #8a8f98; margin-left: .6rem; }
.lanes { margin: .8rem 0; display: flex; gap: .5rem; align-items: center; }
.lanes a { padding: .15rem .6rem; border: 1px solid #333; border-radius: 4px; color: inherit; text-decoration: none; }
.lanes a.on { border-color: #e6e6e6; }
form { display: grid; gap: .4rem; max-width: 22rem; margin: 1rem 0; }
input { font: inherit; padding: .3rem; width: 100%; background: #14171c; color: inherit; border: 1px solid #333; }
input[aria-invalid='true'] { border-color: #e5484d; }
button { font: inherit; padding: .3rem .8rem; cursor: pointer; }
.err { color: #e5484d; margin: 0; }
.toast { padding: .5rem .8rem; background: #1f2a17; border: 1px solid #5b8a2e; border-radius: 6px; }
</style>
