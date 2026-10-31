// Will pick OwnerHome / WalkerHome by role once the session is available
// (GET /me doesn't return role yet).
export default function HomeRoute() {
  return <h1 className="text-xl font-semibold">Home</h1>
}
