import { useNavigate } from "react-router-dom"

function App() {
  const navigate = useNavigate()

  return (
    <div className="page-wrapper">
      <div className="card">
        <span className="badge">Social Network</span>
        <h1>Welcome to Social</h1>
        <p className="subtitle">
          Activate your account using the verification token sent to your email.
        </p>
        <button className="btn-primary" onClick={() => navigate("/confirm")}>
          Get Verified
        </button>
      </div>
    </div>
  )
}

export default App