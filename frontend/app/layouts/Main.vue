<script setup>

</script>

<template>
  <main class="max-w-full relative">
    <Header /> 
     <article :class="`bg-slate-900  z-0 relative w-full saturate-100`">
            <slot />
    </article>
  </main>
</template>