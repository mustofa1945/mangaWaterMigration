import { library, config } from '@fortawesome/fontawesome-svg-core'
import { FontAwesomeIcon } from '@fortawesome/vue-fontawesome'

import { faUser, faLock, faBars, faSearch, faSliders, faShuffle, faChevronDown , faMagnifyingGlass , faChevronRight , faLink  , faXmark} from '@fortawesome/free-solid-svg-icons'

import '@fortawesome/fontawesome-svg-core/styles.css'

// ❗ penting agar tidak inject CSS dua kali
config.autoAddCss = false

export default defineNuxtPlugin((nuxtApp) => {
  library.add(faBars, faUser, faLock, faSearch, faSliders, faShuffle, faChevronDown , faMagnifyingGlass , faChevronRight , faLink , faXmark )

  nuxtApp.vueApp.component('FontAwesomeIcon', FontAwesomeIcon)
})
