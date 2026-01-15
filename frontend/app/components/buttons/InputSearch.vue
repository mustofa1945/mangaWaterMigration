<template>
    <div class="relative flex items-center mx-2 w-full">
        <font-awesome-icon icon="fa solid fa-magnifying-glass " class="absolute top-2.5 left-3 text-md text-gray-400" />
            <input
                class="px-4 py-2 pl-9 w-full rounded-full bg-gray-800 text-white text-sm focus:outline-none"
                placeholder="Search manga..."
                type="text"
            />
            <button
                class="bg-[#05685e] text-white px-4 py-1 rounded-full text-sm absolute top-[4px] right-[1dvh]"
            >
            <font-awesome-icon icon="fa-link"  />
                Filter
            </button>
        </div>
</template>