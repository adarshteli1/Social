import { useState } from "react"
import { useNavigate, useParams } from "react-router-dom"
import { API_URL } from "./config"

export const ConfirmationPage = () => {
  const { token: paramToken = "" } = useParams()
  const [token, setToken] = useState(paramToken)
  const [username, setUsername] = useState("")
  const [loading, setLoading] = useState(false)
  const redirect = useNavigate()

  const handleConfirm = async (e) => {
    e.preventDefault()
    if (!token.trim()) return

    setLoading(true)
    try {
      const response = await fetch(`${API_URL}/users/activate/${token.trim()}`, {
        method: "PUT",
        headers: {
          "Content-Type": "application/json",
        },
        body: JSON.stringify({ username: username.trim() }),
      })

      if (response.ok) {
        const result = await response.json()
        alert(result.data) // Shows "Activated"
        redirect("/")
      } else {
        alert("Failed to confirm token")
      }
    } catch {
      alert("Could not reach the server")
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="page-wrapper">
      <div className="card">
        <span className="badge">Account Verification</span>
        <h1>Confirm Account</h1>
        <p className="subtitle">
          Enter your username and verification token below to activate your profile.
        </p>

        <form onSubmit={handleConfirm} className="form-group">
          <div className="input-field">
            <label htmlFor="username">Username</label>
            <input
              id="username"
              type="text"
              placeholder="e.g. addy"
              value={username}
              onChange={(e) => setUsername(e.target.value)}
              required
            />
          </div>

          <div className="input-field">
            <label htmlFor="token">Verification Token</label>
            <input
              id="token"
              type="text"
              placeholder="Paste your token here"
              value={token}
              onChange={(e) => setToken(e.target.value)}
              required
            />
          </div>

          <button type="submit" className="btn-primary" disabled={loading}>
            {loading ? "Verifying..." : "Click to confirm"}
          </button>
        </form>

        <button className="btn-link" onClick={() => redirect("/")}>
          ← Back to Home
        </button>
      </div>
    </div>
  )
}