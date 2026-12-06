<template>
  <div class="container section">
    <div class="checkout-layout">
      <!-- Formulario -->
      <div class="checkout-form-wrap">
        <div class="checkout-head">
          <h1 class="display-title" style="font-size: 2.5rem;">Checkout</h1>
          <button
            v-if="configStore.demoMode"
            type="button"
            class="btn btn-outline btn-sm"
            @click="fillDemoData"
          >
            Autocompletar datos de prueba
          </button>
        </div>

        <form ref="checkoutForm" @submit.prevent="submitMercadoPago" class="checkout-form">
          <div class="form-section">
            <h3 class="form-section-title">Datos de Contacto</h3>
            <div class="form-group">
              <label class="form-label">Email *</label>
              <input type="email" class="form-input" v-model="form.email" required>
            </div>
            <div class="form-group">
              <label class="form-label">Teléfono</label>
              <input type="tel" class="form-input" v-model="form.phone">
            </div>
          </div>

          <div class="form-section">
            <h3 class="form-section-title">Datos de Envío</h3>
            <div class="form-group">
              <label class="form-label">Nombre completo *</label>
              <input type="text" class="form-input" v-model="form.name" required>
            </div>
            <div class="form-group">
              <label class="form-label">Dirección *</label>
              <input type="text" class="form-input" v-model="form.address" required>
            </div>
            <div class="form-row">
              <div class="form-group" style="flex:1">
                <label class="form-label">Ciudad *</label>
                <input type="text" class="form-input" v-model="form.city" required>
              </div>
              <div class="form-group" style="flex:1">
                <label class="form-label">Código Postal *</label>
                <input type="text" class="form-input" v-model="form.zip" required>
              </div>
            </div>
            <div class="form-group">
              <label class="form-label">Provincia *</label>
              <select class="form-select" v-model="form.state" required>
                <option value="">Seleccione...</option>
                <option v-for="p in provincias" :key="p" :value="p">{{ p }}</option>
              </select>
            </div>
            <div class="form-group">
              <label class="form-label">Notas del pedido (opcional)</label>
              <textarea class="form-input" v-model="form.notes" rows="3"></textarea>
            </div>
          </div>

          <div class="checkout-actions">
            <button type="submit" class="btn btn-primary btn-full btn-lg" :disabled="loading">
              <span v-if="loading">Procesando...</span>
              <span v-else>{{ configStore.demoMode ? 'Pagar con MercadoPago (Sandbox real)' : 'Pagar con MercadoPago' }}</span>
            </button>

            <button
              v-if="configStore.demoMode"
              type="button"
              class="btn btn-outline btn-full btn-lg"
              :disabled="loading"
              @click="openDemoSimulator"
            >
              Simular pago instantáneo (Modo Demo)
            </button>
          </div>

          <p style="text-align:center;font-size:0.8rem;color:var(--c-text-muted);margin-top:var(--sp-3)">
            🔒 Tu pedido es procesado de forma segura con MercadoPago.
          </p>
        </form>

        <!-- Guía MercadoPago Sandbox en Modo Demo -->
        <details v-if="configStore.demoMode" class="mp-guide glass" open>
          <summary class="mp-guide__title">
            💳 Guía paso a paso: Cómo probar en la app de MercadoPago (Sandbox)
          </summary>
          <div class="mp-guide__body">
            <ol class="mp-guide__steps">
              <li>
                <strong>Abrí en ventana de Incógnito:</strong> así MercadoPago no carga tu sesión personal y evitás el error de mezclar cuenta real con vendedor de prueba.
              </li>
              <li>
                Tocá <strong>«Pagar con MercadoPago (Sandbox real)»</strong> y elegí <strong>«Nueva tarjeta»</strong> (o iniciá sesión con un Comprador de prueba).
              </li>
              <li>
                Completá con cualquiera de estas tarjetas oficiales de prueba y definí el resultado según el <strong>Titular</strong>:
              </li>
            </ol>

            <div class="mp-cards-box">
              <div class="mp-copy-row">
                <span>Visa prueba: <code>4509 9535 6623 3704</code></span>
                <button type="button" class="copy-btn" @click="copyText('4509953566233704', 'Tarjeta Visa')">Copiar</button>
              </div>
              <div class="mp-copy-row">
                <span>Mastercard prueba: <code>5031 7557 3453 0604</code></span>
                <button type="button" class="copy-btn" @click="copyText('5031755734530604', 'Tarjeta Mastercard')">Copiar</button>
              </div>
              <p class="mp-meta">
                CVV: <code>123</code> · Vencimiento: <code>11/2029</code> · DNI: <code>12345678</code>
              </p>
              <div class="mp-outcomes">
                <span class="badge badge-paid">Titular: APRO (Aprobado)</span>
                <span class="badge badge-pending">Titular: CONT (Pendiente)</span>
                <span class="badge badge-cancelled">Titular: OTHE (Rechazado)</span>
              </div>
            </div>
          </div>
        </details>
      </div>

      <!-- Resumen -->
      <div class="checkout-summary-wrap">
        <div class="cart-summary glass">
          <h3 class="summary-title" style="font-size:1.25rem">Resumen de compra</h3>
          <div class="summary-items">
            <div class="s-item" v-for="i in cart.items" :key="`${i.id}-${i.size}-${i.color}`">
              <div class="s-img"><img :src="i.image" /><span class="s-qty">{{ i.quantity }}</span></div>
              <div class="s-info">
                <p class="s-name">{{ i.name }}</p>
                <p class="s-var">{{ i.size }} · {{ i.color }}</p>
              </div>
              <div class="s-price">{{ fmt(i.price * i.quantity) }}</div>
            </div>
          </div>
          <div class="divider" style="margin:var(--sp-4) 0"></div>
          <div class="summary-row"><span>Subtotal</span><span>{{ fmt(cart.subtotal) }}</span></div>
          <div class="summary-row"><span>Envío</span><span>{{ cart.shipping===0?'GRATIS':fmt(cart.shipping) }}</span></div>
          <div class="divider" style="margin:var(--sp-4) 0"></div>
          <div class="summary-row summary-total"><span>Total</span><span>{{ fmt(cart.total) }}</span></div>
        </div>
      </div>
    </div>

    <!-- Modal Simulador de Pago (Modo Demo) -->
    <Teleport to="body">
      <div v-if="demoModalOpen && demoOrder" class="overlay" @click="demoModalOpen = false">
        <div class="demo-modal glass" @click.stop>
          <p class="eyebrow">Simulador de Pasarela</p>
          <h2 class="display-title" style="font-size:1.75rem;margin:var(--sp-2) 0">Orden #{{ demoOrder.ID }}</h2>
          <p style="color:var(--c-text-muted);margin-bottom:var(--sp-6)">
            Total a cobrar: <strong style="color:var(--c-text)">{{ fmt(demoOrder.total) }}</strong>
          </p>
          <p style="font-size:0.85rem;color:var(--c-text-muted);margin-bottom:var(--sp-6)">
            Elegí cómo querés simular la respuesta del pago. Esto actualiza el pedido y el stock real en la base de datos.
          </p>

          <div class="demo-modal__actions">
            <button type="button" class="btn demo-btn-approve" :disabled="simulating" @click="simulateOutcome('approved')">
              ✓ Aprobar pago
            </button>
            <button type="button" class="btn demo-btn-pending" :disabled="simulating" @click="simulateOutcome('pending')">
              ⏱ Dejar pendiente
            </button>
            <button type="button" class="btn demo-btn-reject" :disabled="simulating" @click="simulateOutcome('rejected')">
              ✕ Simular rechazo
            </button>
          </div>

          <button type="button" class="btn btn-ghost btn-sm" style="margin-top:var(--sp-4)" :disabled="simulating" @click="demoModalOpen = false">
            Cancelar
          </button>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup>
import { ref, inject, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useCartStore } from '@/stores/cart'
import { useConfigStore } from '@/stores/config'
import { ordersApi, paymentsApi } from '@/api'

const cart = useCartStore()
const configStore = useConfigStore()
const router = useRouter()
const checkoutForm = ref(null)
const loading = ref(false)
const simulating = ref(false)
const demoModalOpen = ref(false)
const demoOrder = ref(null)
const toast = inject('toast', null)

const provincias = ['Ciudad Autónoma de Buenos Aires (CABA)','Buenos Aires','Catamarca','Chaco','Chubut','Córdoba','Corrientes','Entre Ríos','Formosa','Jujuy','La Pampa','La Rioja','Mendoza','Misiones','Neuquén','Río Negro','Salta','San Juan','San Luis','Santa Cruz','Santa Fe','Santiago del Estero','Tierra del Fuego','Tucumán']

const form = ref({ email:'', phone:'', name:'', address:'', city:'', zip:'', state:'', notes:'' })

onMounted(() => {
  configStore.load()
})

function fmt(p){return new Intl.NumberFormat('es-AR',{style:'currency',currency:'ARS',maximumFractionDigits:0}).format(p)}

function fillDemoData() {
  form.value = {
    email: 'cliente.demo@bellaboutique.com',
    phone: '11 5555-0199',
    name: 'Sofía Martínez',
    address: 'Av. Santa Fe 2450, Piso 4B',
    city: 'Palermo',
    zip: '1425',
    state: 'Ciudad Autónoma de Buenos Aires (CABA)',
    notes: 'Pedido de demostración'
  }
  toast?.info('Datos de prueba completados')
}

async function copyText(val, label) {
  try {
    await navigator.clipboard.writeText(val)
    toast?.success(`${label} copiada`)
  } catch {
    toast?.info(val)
  }
}

async function createOrderRecord() {
  const payload = {
    customer_name: form.value.name,
    customer_email: form.value.email,
    customer_phone: form.value.phone,
    shipping_address: form.value.address,
    city: form.value.city,
    province: form.value.state,
    postal_code: form.value.zip,
    notes: form.value.notes,
    items: cart.items.map(i => ({ product_id: i.id, quantity: i.quantity, size: i.size, color: i.color }))
  }
  const orderRes = await ordersApi.create(payload)
  return orderRes.data
}

async function submitMercadoPago() {
  if (cart.count === 0) return toast?.error('El carrito está vacío')
  loading.value = true
  try {
    const order = await createOrderRecord()
    const payRes = await paymentsApi.create(order.ID, order.public_token)
    if (payRes.data.init_point) {
      window.location.href = payRes.data.init_point
    } else {
      toast?.error('No se pudo iniciar el pago con MercadoPago.')
    }
  } catch (e) {
    console.error("Error Checkout:", e.response?.data || e)
    toast?.error(e.response?.data?.error || 'Error al procesar la orden. Intentá nuevamente.')
  } finally {
    loading.value = false
  }
}

async function openDemoSimulator() {
  if (cart.count === 0) return toast?.error('El carrito está vacío')
  if (checkoutForm.value && !checkoutForm.value.reportValidity()) return
  loading.value = true
  try {
    const order = await createOrderRecord()
    demoOrder.value = order
    demoModalOpen.value = true
  } catch (e) {
    console.error("Error Demo Checkout:", e.response?.data || e)
    toast?.error(e.response?.data?.error || 'Error al crear la orden demo.')
  } finally {
    loading.value = false
  }
}

async function simulateOutcome(outcome) {
  if (!demoOrder.value) return
  simulating.value = true
  try {
    await paymentsApi.simulateDemo(demoOrder.value.ID, demoOrder.value.public_token, outcome)
    const id = demoOrder.value.ID
    demoModalOpen.value = false
    if (outcome === 'approved') {
      router.push(`/pago/exitoso?order=${id}`)
    } else if (outcome === 'pending') {
      router.push(`/pago/pendiente?order=${id}`)
    } else {
      router.push(`/pago/fallido?order=${id}`)
    }
  } catch (e) {
    toast?.error(e.response?.data?.error || 'Error al simular el pago')
  } finally {
    simulating.value = false
  }
}
</script>

<style scoped>
.checkout-layout { display: grid; grid-template-columns: 1fr 400px; gap: var(--sp-12); align-items: start; }
@media(max-width:992px){.checkout-layout{grid-template-columns:1fr; flex-direction:column-reverse; display:flex;}}

.checkout-head { display: flex; align-items: center; justify-content: space-between; gap: var(--sp-4); flex-wrap: wrap; margin-bottom: var(--sp-8); }
.checkout-actions { display: flex; flex-direction: column; gap: var(--sp-3); margin-top: var(--sp-6); }

.form-section { margin-bottom: var(--sp-8); }
.form-section-title { font-family: var(--font-display); font-size: 1.5rem; margin-bottom: var(--sp-4); padding-bottom: var(--sp-2); border-bottom: 1px solid var(--c-border); }
.form-row { display: flex; gap: var(--sp-4); }
@media(max-width:480px){.form-row{flex-direction:column;}}

.mp-guide { margin-top: var(--sp-8); padding: var(--sp-6); border-radius: var(--r-lg); border: 1px solid var(--c-border-rose); }
.mp-guide__title { cursor: pointer; font-weight: 600; font-size: 0.95rem; color: var(--c-rose-light); }
.mp-guide__body { margin-top: var(--sp-4); font-size: 0.85rem; color: var(--c-text-muted); }
.mp-guide__steps { padding-left: 1.25rem; display: flex; flex-direction: column; gap: var(--sp-2); margin-bottom: var(--sp-4); }
.mp-cards-box { background: rgba(0,0,0,0.25); border: 1px solid var(--c-border); border-radius: var(--r-md); padding: var(--sp-4); display: flex; flex-direction: column; gap: var(--sp-2); }
.mp-copy-row { display: flex; align-items: center; justify-content: space-between; gap: var(--sp-2); flex-wrap: wrap; }
.mp-copy-row code, .mp-meta code { background: rgba(255,255,255,0.08); padding: 0.15rem 0.4rem; border-radius: 4px; color: var(--c-text); font-size: 0.82rem; }
.copy-btn { font-size: 0.75rem; padding: 0.25rem 0.6rem; border-radius: var(--r-full); border: 1px solid var(--c-border-rose); color: var(--c-rose-light); }
.copy-btn:hover { background: rgba(201,132,122,0.15); }
.mp-meta { font-size: 0.8rem; margin-top: var(--sp-1); }
.mp-outcomes { display: flex; flex-wrap: wrap; gap: var(--sp-2); margin-top: var(--sp-2); }

.demo-modal { position: fixed; top: 50%; left: 50%; transform: translate(-50%, -50%); width: calc(100% - 2rem); max-width: 440px; padding: var(--sp-8); border-radius: var(--r-xl); text-align: center; }
.demo-modal__actions { display: flex; flex-direction: column; gap: var(--sp-3); }
.demo-btn-approve { background: rgba(72,199,142,0.2); border: 1px solid #48c78e; color: #48c78e; justify-content: center; }
.demo-btn-approve:hover { background: rgba(72,199,142,0.3); }
.demo-btn-pending { background: rgba(201,169,110,0.2); border: 1px solid var(--c-gold); color: var(--c-gold-light); justify-content: center; }
.demo-btn-pending:hover { background: rgba(201,169,110,0.3); }
.demo-btn-reject { background: rgba(255,91,91,0.15); border: 1px solid #ff5b5b; color: #ff7b7b; justify-content: center; }
.demo-btn-reject:hover { background: rgba(255,91,91,0.25); }

.checkout-summary-wrap { position: sticky; top: 100px; }
.cart-summary { padding: var(--sp-6); border-radius: var(--r-lg); }
.s-item { display: flex; gap: var(--sp-3); align-items: center; margin-bottom: var(--sp-3); }
.s-img { position: relative; width: 64px; height: 64px; border-radius: var(--r-md); background: var(--c-bg-3); flex-shrink: 0; }
.s-img img { width: 100%; height: 100%; object-fit: cover; border-radius: var(--r-md); }
.s-qty { position: absolute; top: -8px; right: -8px; background: var(--c-rose); color: white; width: 20px; height: 20px; border-radius: 50%; font-size: 0.7rem; display: flex; align-items: center; justify-content: center; font-weight: bold; }
.s-info { flex: 1; min-width: 0; }
.s-name { font-size: 0.9rem; font-weight: 500; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.s-var { font-size: 0.8rem; color: var(--c-text-muted); }
.s-price { font-size: 0.95rem; font-weight: 600; }
.summary-row { display: flex; justify-content: space-between; margin-bottom: var(--sp-2); color: var(--c-text-muted); }
.summary-total { font-size: 1.25rem; font-weight: 600; color: var(--c-text); margin-bottom: 0; }
</style>
