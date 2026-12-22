<template>
  <div v-if="isOpen" class="fixed inset-0 z-50 overflow-y-auto" aria-labelledby="modal-title" role="dialog" aria-modal="true">
    <div class="flex items-center justify-center min-h-screen pt-4 px-4 pb-20 text-center sm:block sm:p-0">
      
      <!-- Overlay -->
      <div class="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity" aria-hidden="true" @click="closeModal"></div>

      <span class="hidden sm:inline-block sm:align-middle sm:h-screen" aria-hidden="true">&#8203;</span>

      <!-- Modal Panel -->
      <div class="relative inline-block align-bottom bg-white rounded-lg text-left overflow-hidden shadow-xl transform transition-all sm:my-8 sm:align-middle sm:max-w-xl w-full">
        <div class="bg-white px-4 pt-5 pb-4 sm:p-6 sm:pb-4">
          <div class="sm:flex sm:items-start">
            <div class="mt-3 text-center sm:mt-0 sm:ml-4 sm:text-left w-full">
              <h3 class="text-lg leading-6 font-medium text-gray-900" id="modal-title">
                {{ isEditMode ? 'Edit Produk' : 'Tambah Produk Baru' }}
              </h3>
              
              <form @submit.prevent="handleSubmit" class="mt-4 space-y-4">
                
                <!-- Image Upload -->
                <div>
                    <label class="block text-sm font-medium text-gray-700">Foto Produk</label>
                    <div class="mt-1 flex items-center gap-4">
                        <div v-if="imagePreview" class="w-16 h-16 rounded-lg overflow-hidden border border-gray-200">
                            <img :src="imagePreview" class="w-full h-full object-cover">
                        </div>
                        <div v-else class="w-16 h-16 rounded-lg bg-gray-100 flex items-center justify-center text-gray-400">
                            <Image class="w-8 h-8" />
                        </div>
                        <label class="cursor-pointer bg-white py-2 px-3 border border-gray-300 rounded-md shadow-sm text-sm leading-4 font-medium text-gray-700 hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-indigo-500">
                            Upload
                            <input type="file" class="hidden" @change="handleFileUpload" accept="image/*">
                        </label>
                    </div>
                </div>

                <!-- Product Name -->
                <div>
                  <label class="block text-sm font-medium text-gray-700">Nama Produk</label>
                  <input v-model="form.name" type="text" required class="mt-1 block w-full border border-gray-300 rounded-md shadow-sm py-2 px-3 focus:outline-none focus:ring-blue-500 focus:border-blue-500 sm:text-sm">
                </div>

                <!-- Base Unit -->
                <div>
                  <label class="block text-sm font-medium text-gray-700">Satuan Dasar (Contoh: Pcs, Kg)</label>
                  <input v-model="form.base_unit" type="text" required class="mt-1 block w-full border border-gray-300 rounded-md shadow-sm py-2 px-3 focus:outline-none focus:ring-blue-500 focus:border-blue-500 sm:text-sm">
                </div>

                <!-- Stock Qty -->
                <div>
                  <label class="block text-sm font-medium text-gray-700">Stok</label>
                  <input v-model="form.stock_qty" type="number" min="0" required class="mt-1 block w-full border border-gray-300 rounded-md shadow-sm py-2 px-3 focus:outline-none focus:ring-blue-500 focus:border-blue-500 sm:text-sm">
                </div>

                <div class="border-t pt-4">
                    <div class="flex items-center justify-between mb-3">
                        <h4 class="text-sm font-bold text-gray-700">Harga & Konversi Satuan</h4>
                        <button
                            type="button"
                            @click="addUnit"
                            class="inline-flex items-center gap-1 px-2.5 py-1 text-xs font-medium text-blue-700 bg-blue-50 hover:bg-blue-100 rounded-md border border-blue-200 transition"
                        >
                            + Tambah Satuan
                        </button>
                    </div>

                    <div class="space-y-3 max-h-80 overflow-y-auto pr-1">
                        <div
                            v-for="(unit, index) in units"
                            :key="unit.id ? `saved-${unit.id}` : `new-${index}`"
                            class="bg-gray-50 p-3 rounded-lg border border-gray-200 space-y-3"
                        >
                            <div class="flex items-center justify-between">
                                <div class="flex items-center gap-2">
                                    <span class="text-xs font-semibold text-gray-700">
                                        {{ index === 0 ? 'Satuan Dasar' : `Satuan Tambahan #${index}` }}
                                    </span>
                                    <span
                                        v-if="unit.id"
                                        class="px-1.5 py-0.5 text-[10px] font-medium bg-gray-200 text-gray-600 rounded"
                                    >
                                        Tersimpan
                                    </span>
                                </div>
                                <button
                                    v-if="index > 0 && !unit.id"
                                    type="button"
                                    @click="removeUnit(index)"
                                    class="text-xs font-medium text-red-600 hover:text-red-700"
                                >
                                    Hapus
                                </button>
                            </div>

                            <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
                                <div>
                                    <label class="block text-xs font-medium text-gray-500">Nama Satuan</label>
                                    <input
                                        v-if="index === 0"
                                        :value="form.base_unit"
                                        type="text"
                                        disabled
                                        placeholder="Mengikuti satuan dasar"
                                        class="mt-1 block w-full border border-gray-200 bg-gray-100 text-gray-600 rounded-md shadow-sm py-1.5 px-3 text-sm cursor-not-allowed"
                                    >
                                    <input
                                        v-else
                                        v-model="unit.unit_name"
                                        type="text"
                                        required
                                        placeholder="Contoh: Box, Pack, Karung"
                                        class="mt-1 block w-full border border-gray-300 rounded-md shadow-sm py-1.5 px-3 text-sm"
                                    >
                                </div>
                                <div>
                                    <label class="block text-xs font-medium text-gray-500">Isi (dalam satuan dasar)</label>
                                    <input
                                        v-model.number="unit.conversion_factor"
                                        type="number"
                                        min="1"
                                        step="1"
                                        required
                                        :disabled="index === 0 || Boolean(unit.id)"
                                        :class="[
                                            'mt-1 block w-full border rounded-md shadow-sm py-1.5 px-3 text-sm',
                                            (index === 0 || unit.id)
                                                ? 'border-gray-200 bg-gray-100 text-gray-600 cursor-not-allowed'
                                                : 'border-gray-300'
                                        ]"
                                    >
                                    <p v-if="index > 0 && unit.id" class="mt-1 text-[11px] text-gray-500">
                                        Isi satuan tersimpan dikunci agar perhitungan stok retur tetap akurat.
                                    </p>
                                </div>
                            </div>

                            <div class="grid grid-cols-2 gap-3">
                                <div>
                                    <label class="block text-xs font-medium text-gray-500">Harga Beli</label>
                                    <input v-model.number="unit.buy_price" type="number" min="0" step="any" required class="mt-1 block w-full border border-gray-300 rounded-md shadow-sm py-1.5 px-3 text-sm">
                                </div>
                                <div>
                                    <label class="block text-xs font-medium text-gray-500">Harga Jual</label>
                                    <input v-model.number="unit.sell_price" type="number" min="0" step="any" required class="mt-1 block w-full border border-gray-300 rounded-md shadow-sm py-1.5 px-3 text-sm">
                                </div>
                            </div>
                        </div>
                    </div>
                </div>

                <div v-if="formError" class="bg-red-50 border border-red-200 p-3 rounded text-xs text-red-700">
                    {{ formError }}
                </div>

                <div class="bg-blue-50 p-3 rounded text-xs text-blue-700">
                    <p>Satuan dasar otomatis mengikuti kolom Satuan Dasar dengan isi 1. Satuan yang sudah tersimpan tidak dapat dihapus dan isinya dikunci untuk menjaga riwayat transaksi & retur. Anda dapat menambahkan satuan baru kapan saja.</p>
                </div>

                <div class="flex justify-end gap-3 mt-6">
                    <button type="button" @click="closeModal" class="inline-flex justify-center py-2 px-4 border border-transparent shadow-sm text-sm font-medium rounded-md text-gray-700 bg-gray-100 hover:bg-gray-200 focus:outline-none">
                        Batal
                    </button>
                    <button type="submit" :disabled="loading" class="inline-flex justify-center py-2 px-4 border border-transparent shadow-sm text-sm font-medium rounded-md text-white bg-blue-600 hover:bg-blue-700 focus:outline-none">
                        {{ loading ? 'Menyimpan...' : (isEditMode ? 'Update Produk' : 'Simpan Produk') }}
                    </button>
                </div>

              </form>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, watch, computed } from 'vue'
import { Image } from 'lucide-vue-next'

const props = defineProps({
  isOpen: Boolean,
  loading: Boolean,
  product: {
    type: Object,
    default: () => null
  }
})

const emit = defineEmits(['close', 'submit'])

const isEditMode = computed(() => props.product && props.product.id)

const createBaseUnit = () => ({
    id: null,
    unit_name: '',
    conversion_factor: 1,
    buy_price: 0,
    sell_price: 0
})

const form = reactive({
    name: '',
    base_unit: '',
    stock_qty: 0,
})

const units = ref([createBaseUnit()])
const formError = ref('')

const selectedFile = ref(null)
const imagePreview = ref(null)

// Keep base unit name synced with form.base_unit
watch(() => form.base_unit, (val) => {
    if (units.value.length > 0) {
        units.value[0].unit_name = val
    }
})

const addUnit = () => {
    units.value.push({
        id: null,
        unit_name: '',
        conversion_factor: '',
        buy_price: 0,
        sell_price: 0
    })
}

const removeUnit = (index) => {
    if (index > 0 && !units.value[index]?.id) {
        units.value.splice(index, 1)
    }
}

// Reset function defined BEFORE watcher
const resetForm = () => {
    form.name = ''
    form.base_unit = ''
    form.stock_qty = 0
    units.value = [createBaseUnit()]
    formError.value = ''
    selectedFile.value = null
    imagePreview.value = null
}

// Watch for product change to prefill form
watch(() => props.product, (newProduct) => {
    formError.value = ''
    if (newProduct && newProduct.id) {
        form.name = newProduct.name || ''
        form.base_unit = newProduct.base_unit || ''
        form.stock_qty = newProduct.stock_qty || 0
        
        // Prefill all saved units, placing base unit (conversion_factor === 1) first
        if (newProduct.units && newProduct.units.length > 0) {
            const copied = newProduct.units.map(u => ({
                id: u.id,
                unit_name: u.unit_name || '',
                conversion_factor: Number(u.conversion_factor),
                buy_price: Number(u.buy_price ?? 0),
                sell_price: Number(u.sell_price ?? 0)
            }))
            let baseIndex = copied.findIndex(u => u.conversion_factor === 1)
            if (baseIndex === -1) baseIndex = 0
            const [baseUnit] = copied.splice(baseIndex, 1)
            baseUnit.unit_name = form.base_unit
            units.value = [baseUnit, ...copied]
        } else {
            const baseUnit = createBaseUnit()
            baseUnit.unit_name = form.base_unit
            units.value = [baseUnit]
        }
        
        // Prefill image
        if (newProduct.image_path) {
            imagePreview.value = newProduct.image_path.startsWith('http') ? newProduct.image_path : `http://localhost:3000${newProduct.image_path}`
        } else {
            imagePreview.value = null
        }
    } else {
        resetForm()
    }
}, { immediate: true })

const closeModal = () => {
    resetForm()
    emit('close')
}

const handleFileUpload = (event) => {
    const file = event.target.files[0]
    if (file) {
        selectedFile.value = file
        imagePreview.value = URL.createObjectURL(file)
    }
}

const validateAndBuildUnits = (includeIds) => {
    const trimmedBaseUnit = form.base_unit.trim()
    if (!trimmedBaseUnit) {
        formError.value = 'Satuan dasar wajib diisi.'
        return null
    }

    const seenNames = new Set()
    const payload = []

    for (let i = 0; i < units.value.length; i++) {
        const u = units.value[i]
        const unitName = i === 0 ? trimmedBaseUnit : (u.unit_name || '').trim()
        if (!unitName) {
            formError.value = `Nama satuan pada baris #${i + 1} wajib diisi.`
            return null
        }

        const key = unitName.toLowerCase()
        if (seenNames.has(key)) {
            formError.value = `Nama satuan "${unitName}" duplikat. Gunakan nama satuan yang berbeda.`
            return null
        }
        seenNames.add(key)

        const rawFactor = i === 0 ? 1 : u.conversion_factor
        const factor = Number(rawFactor)
        if (rawFactor === '' || rawFactor === null || rawFactor === undefined || !Number.isInteger(factor) || factor <= 0) {
            formError.value = `Isi satuan "${unitName}" harus berupa bilangan bulat lebih dari 0.`
            return null
        }

        const buyPrice = parseFloat(u.buy_price)
        const sellPrice = parseFloat(u.sell_price)
        if (Number.isNaN(buyPrice) || buyPrice < 0) {
            formError.value = `Harga beli untuk satuan "${unitName}" tidak boleh negatif.`
            return null
        }
        if (Number.isNaN(sellPrice) || sellPrice < 0) {
            formError.value = `Harga jual untuk satuan "${unitName}" tidak boleh negatif.`
            return null
        }

        const unitData = {
            unit_name: unitName,
            conversion_factor: factor,
            buy_price: buyPrice,
            sell_price: sellPrice
        }
        if (includeIds && u.id) {
            unitData.id = u.id
        }
        payload.push(unitData)
    }

    return payload
}

const handleSubmit = () => {
    formError.value = ''

    const unitsPayload = validateAndBuildUnits(Boolean(isEditMode.value))
    if (!unitsPayload) {
        return
    }

    if (isEditMode.value) {
        // Edit Mode - Send product data with ID and all units
        const updateData = {
            id: props.product.id,
            name: form.name.trim(),
            base_unit: form.base_unit.trim(),
            stock_qty: parseInt(form.stock_qty, 10),
            units: unitsPayload
        }
        emit('submit', updateData, selectedFile.value)
    } else {
        // Add Mode - Use FormData
        const productData = {
            name: form.name.trim(),
            base_unit: form.base_unit.trim(),
            stock_qty: parseInt(form.stock_qty, 10),
            min_stock_alert: 10,
            units: unitsPayload
        }

        const formData = new FormData()
        if (selectedFile.value) {
            formData.append('image', selectedFile.value)
        }
        formData.append('data', JSON.stringify(productData))

        emit('submit', formData)
    }
}
</script>
