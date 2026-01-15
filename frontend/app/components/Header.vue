<template>
  <header class="bg-[#07090A] border-b border-white/5 sticky top-0 z-50 backdrop-blur-md bg-opacity-95">
    
    <transition
      enter-active-class="transition duration-300 ease-out"
      enter-from-class="opacity-0"
      enter-to-class="opacity-100"
      leave-active-class="transition duration-200 ease-in"
      leave-from-class="opacity-100"
      leave-to-class="opacity-0"
    >
      <div 
        v-if="isSearchOpen" 
        class="fixed inset-0 bg-black/60 backdrop-blur-sm z-[55]"
        @click="isSearchOpen = false"
      ></div>
    </transition>

    <transition
      enter-active-class="transition duration-100 ease-in"
      enter-from-class="opacity-0"
      enter-to-class="opacity-100"
      leave-active-class="transition delay-100 duration-200 ease-in"
      leave-from-class="opacity-100"
      leave-to-class=" opacity-0"
    >
    <div v-if="isSearchOpen" class="absolute inset-0 bg-slate-950/60 backdrop-blur-sm z-[40] left-0 h-[34rem]">

    </div>

    </transition>
    <transition
      enter-active-class="transition delay-100 duration-300 ease-out"
      enter-from-class="transform -translate-y-full opacity-0"
      enter-to-class="transform translate-y-0 opacity-100"
      leave-active-class="transition duration-200 ease-in"
      leave-from-class="transform translate-y-0 opacity-100"
      leave-to-class="transform -translate-y-full opacity-0"
    >
      <div  @click.self="isSearchOpen = false" v-if="isSearchOpen" class="mobile-search-bar absolute top-0 fixed transparent w-full h-[34rem]  p-4  z-[60]">
        <div class="flex items-center gap-3 max-w-3xl mx-auto">
          <InputSearch class="flex-1" /> 
        </div>  
      </div>
    </transition>

    <div class="flex items-center justify-between px-6 py-3">
      
      <div class="min-[1201px]:hidden flex items-center">
        <HeadlessPopover v-slot="{ open }">
          <HeadlessPopoverButton class="text-slate-400 hover:text-sky-400 p-2 transition-colors outline-none">
            <font-awesome-icon :icon="open ? 'fa-solid fa-xmark' : 'fa-solid fa-bars'" class="text-xl" />
          </HeadlessPopoverButton>

          <transition
            enter-active-class="transition duration-200 ease-out"
            enter-from-class="transform -translate-y-4 opacity-0"
            enter-to-class="transform translate-y-0 opacity-100"
            leave-active-class="transition duration-150 ease-in"
            leave-from-class="transform translate-y-0 opacity-100"
            leave-to-class="transform -translate-y-4 opacity-0"
          >
            <HeadlessPopoverPanel class="absolute top-full left-0 w-full max-w-lg bg-[#0F172A] border-b border-white/10 shadow-2xl z-40 p-6">
              <div class="flex flex-col gap-y-4 font-medium text-slate-300">
                <button @click="toggleMenu('types')" class="flex justify-between items-center hover:text-sky-400">
                  Types <font-awesome-icon icon="fa-solid fa-chevron-down" :class="{'rotate-180': activeMenu === 'types'}" class="text-[10px] transition-transform" />
                </button>
                <div v-if="activeMenu === 'types'" class="pl-4 flex flex-col gap-2 text-sm text-slate-400 border-l border-white/5">
                  <a href="#">Manga</a>
                  <a href="#">Manhwa</a>
                </div>

                <button @click="toggleMenu('genre')" class="flex justify-between items-center hover:text-sky-400">
                  Genre <font-awesome-icon icon="fa-solid fa-chevron-down" :class="{'rotate-180': activeMenu === 'genre'}" class="text-[10px] transition-transform" />
                </button>
                <div v-if="activeMenu === 'genre'" class="pl-4 grid grid-cols-2 gap-2 text-sm text-slate-400 border-l border-white/5">
                  <a href="#">Action</a>
                  <a href="#">Romance</a>
                </div>

                <NuxtLink to="/" class="hover:text-sky-400">Newest</NuxtLink>
                <NuxtLink to="/" class="hover:text-sky-400">Update</NuxtLink>
                <NuxtLink to="/" class="hover:text-sky-400">Added</NuxtLink>
                <button class="flex items-center gap-2 text-sky-500 font-bold">
                  <font-awesome-icon icon="fa-solid fa-shuffle" /> Random
                </button>
              </div>
            </HeadlessPopoverPanel>
          </transition>
        </HeadlessPopover>
      </div>

      <nav class="hidden min-[1201px]:flex  items-center gap-x-8 font-medium text-sm tracking-wide text-slate-400">
        <div class="relative">
          <button @click.stop="toggleMenu('types')" :class="['flex items-center gap-2 hover:text-sky-400 transition-all', activeMenu === 'types' ? 'text-sky-400' : '']">
            Types <font-awesome-icon icon="fa-solid fa-chevron-down" :class="{'rotate-180': activeMenu === 'types'}" class="text-[10px] transition-transform" />
          </button>
          <transition v-bind="fadeDownTransition">
            <div v-if="activeMenu === 'types'" class="absolute top-10 left-0 w-44 bg-[#0F172A] border border-white/10 rounded-xl shadow-2xl p-1.5 z-50">
              <a href="#" class="block px-4 py-2 hover:bg-white/5 hover:text-sky-400 rounded-lg transition-colors">Manga</a>
              <a href="#" class="block px-4 py-2 hover:bg-white/5 hover:text-sky-400 rounded-lg transition-colors">Manhwa</a>
            </div>
          </transition>
        </div>

        <div class="relative">
          <button @click.stop="toggleMenu('genre')" :class="['flex items-center gap-2 hover:text-sky-400 transition-all', activeMenu === 'genre' ? 'text-sky-400' : '']">
            Genre <font-awesome-icon icon="fa-solid fa-chevron-down" :class="{'rotate-180': activeMenu === 'genre'}" class="text-[10px] transition-transform" />
          </button>
          <transition v-bind="fadeDownTransition">
            <div v-if="activeMenu === 'genre'" class="absolute top-10 left-0 w-72 bg-[#0F172A] border border-white/10 rounded-xl shadow-2xl p-4 grid grid-cols-2 gap-1 z-50">
              <a href="#" class="px-3 py-2 hover:bg-white/5 hover:text-sky-400 rounded-lg text-xs transition-colors">Action</a>
              <a href="#" class="px-3 py-2 hover:bg-white/5 hover:text-sky-400 rounded-lg text-xs transition-colors">Romance</a>
            </div>
          </transition>
        </div>

        <NuxtLink to="/" class="hover:text-sky-400 transition-colors">Newest</NuxtLink>
        <NuxtLink to="/" class="hover:text-sky-400 transition-colors">Update</NuxtLink>
        <NuxtLink to="/" class="hover:text-sky-400 transition-colors">Added</NuxtLink>
        <button class="flex items-center gap-2 text-slate-400 hover:text-sky-400 transition-all group">
          <font-awesome-icon icon="fa-solid fa-shuffle" class="text-sky-500 group-hover:rotate-12 transition-transform" />
          <span>Random</span>
        </button>
      </nav>

      <div class="flex items-center gap-x-4 flex-1 justify-end ml-4">
        
        <div class="hidden min-[577px]:flex items-center gap-x-4 w-full">
          <InputSearch class="w-full" />
          <BoxIcon 
            :options="{ title: 'Login', icon: 'fa-chevron-right', reverse: false }"
            class="w-[90px] rounded-full bg-sky-600 hover:bg-sky-500 text-white h-[2.2rem] flex justify-center items-center gap-x-2 transition-all font-semibold text-xs cursor-pointer shadow-lg shadow-sky-900/20" 
          />
        </div>

        <div class="flex min-[577px]:hidden items-center gap-x-1">
          <button @click="isSearchOpen = true" class="search-trigger w-10 h-10 text-slate-400 hover:text-sky-400 transition-colors">
            <font-awesome-icon icon="fa-solid fa-magnifying-glass" class="text-lg" />
          </button>
          
          <button class="w-10 h-10 text-slate-400 hover:text-sky-400 transition-colors">
            <font-awesome-icon icon="fa-solid fa-user" class="text-lg" />
          </button>
        </div>

      </div>
    </div>
  </header>
</template>

<script setup>
import { ref, onMounted, onUnmounted, watch } from 'vue'
import { Popover as HeadlessPopover, PopoverButton as HeadlessPopoverButton, PopoverPanel as HeadlessPopoverPanel } from '@headlessui/vue'
import InputSearch from './buttons/InputSearch.vue'
import BoxIcon from './buttons/BoxIcon.vue'

const activeMenu = ref(null)

const isSearchOpen = ref(false)

const toggleMenu = (menuName) => {
  activeMenu.value = activeMenu.value === menuName ? null : menuName
}

const fadeDownTransition = {
  enterActiveClass: "transition duration-200 ease-out",
  enterFromClass: "transform -translate-y-2 opacity-0",
  enterToClass: "transform translate-y-0 opacity-100",
  leaveActiveClass: "transition duration-150 ease-in",
  leaveFromClass: "transform translate-y-0 opacity-100",
  leaveToClass: "transform -translate-y-2 opacity-0"
}

// Mencegah scroll body saat search mobile terbuka
watch(isSearchOpen, (val) => {
  if (process.client) {
    document.body.style.overflow = val ? 'hidden' : ''
  }
})

const handleClickOutside = (e) => {
  if (!e.target.closest('nav') && !e.target.closest('button')) {
    activeMenu.value = null
  }
  
  if (isSearchOpen.value && !e.target.closest('.mobile-search-bar') && !e.target.closest('.search-trigger')) {
    isSearchOpen.value = false
  }
}

onMounted(() => {
  window.addEventListener('mousedown', handleClickOutside)
})

onUnmounted(() => {
  window.removeEventListener('mousedown', handleClickOutside)
})
</script>