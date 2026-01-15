<script setup>  
// const emit = defineEmits(['slide'])
defineProps(['options'])
</script>    
<template>  
    <div @click='$emit("slide")' :class="[options.reverse ? 'flex-row-reverse' : '' , 'bg-gray-700  flex items-center  text-md hover:brightness-115']">
            <span :class="[options?.isVisible]">{{ options.title }}</span>
            <font-awesome-icon :icon="['fa-solid' , options.icon]" class="text-sm" ></font-awesome-icon>
        </div> 
</template>