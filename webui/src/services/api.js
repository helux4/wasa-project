import axios from './axios.js'

export const login = name => axios.post('/session', { name }).then(r => r.data.identifier)

export const getUsers = () => axios.get('/users').then(r => r.data || [])
export const setMyUserName = (id, username) => axios.put(`/users/${id}/username`, { username })
export const setMyPhoto = (id, photoUrl) => axios.put(`/users/${id}/photo`, { photo_url: photoUrl })

export const getMyConversations = () => axios.get('/conversations').then(r => r.data || [])
export const createConversation = (name, isGroup, members) =>
  axios.post('/conversations', { name, is_group: isGroup, members }).then(r => r.data)
export const setGroupName = (id, name) => axios.put(`/conversations/${id}/name`, { name })
export const setGroupPhoto = (id, photoUrl) => axios.put(`/conversations/${id}/photo`, { photo_url: photoUrl })
export const addToGroup = (id, members) => axios.post(`/conversations/${id}/members`, { members })
export const leaveGroup = (id, userId) => axios.delete(`/conversations/${id}/members/${userId}`)

export const getConversation = id => axios.get(`/conversations/${id}/messages`).then(r => r.data || [])
export const sendMessage = (id, msg) => axios.post(`/conversations/${id}/messages`, msg).then(r => r.data)
export const deleteMessage = (convId, msgId) => axios.delete(`/conversations/${convId}/messages/${msgId}`)
export const forwardMessage = (convId, msgId, targetConvId) =>
  axios.post(`/conversations/${convId}/messages/${msgId}/forward`, { conversation_id: targetConvId })
export const commentMessage = (convId, msgId, userId, emoji) =>
  axios.put(`/conversations/${convId}/messages/${msgId}/reactions`, { user_id: userId, emoji })
export const uncommentMessage = (convId, msgId, userId) =>
  axios.delete(`/conversations/${convId}/messages/${msgId}/reactions`, { params: { user_id: userId } })
export const markAsRead = (convId, msgId, userId) =>
  axios.post(`/conversations/${convId}/messages/${msgId}/read`, { user_id: userId })

export function readImage(file, maxSize = 800, quality = 0.75, keepGif = false) {
  return new Promise((resolve, reject) => {
    const reader = new FileReader()
    reader.onerror = () => reject(new Error('lettura non riuscita'))
    reader.onload = () => {
      const img = new Image()
      img.onerror = () => reject(new Error('immagine non valida'))
      img.onload = () => {
        if (keepGif && file.type === 'image/gif') {
          resolve(reader.result)
          return
        }
        const scale = Math.min(1, maxSize / Math.max(img.width, img.height))
        const canvas = document.createElement('canvas')
        canvas.width = Math.round(img.width * scale)
        canvas.height = Math.round(img.height * scale)
        const ctx = canvas.getContext('2d')
        ctx.fillStyle = '#ffffff'
        ctx.fillRect(0, 0, canvas.width, canvas.height)
        ctx.drawImage(img, 0, 0, canvas.width, canvas.height)
        resolve(canvas.toDataURL('image/jpeg', quality))
      }
      img.src = reader.result
    }
    reader.readAsDataURL(file)
  })
}