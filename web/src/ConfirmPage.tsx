import { useNavigate, useParams } from 'react-router-dom'
import { API_URL } from './config'

export const ConfirmPage = () => {
  const { token = '' } = useParams()
  const navigate = useNavigate()

  const handleConfirm = async () => {
    const response = await fetch(`${API_URL}/users/activate/${token}`, {
      method: 'PUT',
    })

    if (response.ok) {
      navigate('/')
    } else {
      alert('Failed to confirm the token')
    }
  }

  return (
    <div>
      <h1>Confirm</h1>
      <button onClick={handleConfirm}>Click to Confirm</button>
    </div>
  )
}