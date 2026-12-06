<template>
  <div class="not-found">
    <div class="not-found__card glass">
      <p class="eyebrow">Error 404</p>
      <h1 class="display-title" style="font-size:3rem;margin:var(--sp-3) 0">Página no encontrada</h1>
      <p style="color:var(--c-text-muted);margin-bottom:var(--sp-8)">
        La página que estás buscando no existe o fue movida.
      </p>
      <div class="not-found__actions">
        <router-link to="/" class="btn btn-primary">Volver al inicio</router-link>
        <router-link to="/catalogo" class="btn btn-outline">Ver catálogo</router-link>
      </div>
    </div>
  </div>
</template>

<style scoped>
.not-found { min-height: 75vh; display: flex; align-items: center; justify-content: center; padding: var(--sp-6); }
.not-found__card { max-width: 520px; width: 100%; text-align: center; padding: var(--sp-12); border-radius: var(--r-xl); }
.not-found__actions { display: flex; gap: var(--sp-4); justify-content: center; flex-wrap: wrap; }
</style>
