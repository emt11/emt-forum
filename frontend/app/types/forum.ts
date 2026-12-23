import type { components } from './openapi'
export type Models = components['schemas']
export type User = Models['User']
export type Doc = Models['Document']
export type Post = Models['Post']
export type Reply = Models['Comment']
export type Attachment = Models['Attachment']
export type Media = Models['Media']
export type Paper = 'white' | 'cream' | 'mint' | 'dark'
export type FeedFilters = {
  sort?: string
  category?: string
  hasImages?: boolean
  days?: string
}
export interface Preferences {
  theme: 'light' | 'dark' | 'auto'
  scene: 'auto' | 'day' | 'night' | 'classroom' | 'ride' | 'custom'
  customId: string
  customName: string
  video: boolean
  motion: boolean
  brightness: number
  blur: number
  autoplay: boolean
  pauseEditing: boolean
  compact: boolean
  paper: Paper | 'auto'
  fontSize: number
  tocWidth: number
}
