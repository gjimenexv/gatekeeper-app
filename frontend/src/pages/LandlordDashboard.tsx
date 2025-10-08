import { useState, useEffect } from 'react'
import { entryRequestAPI, analyticsAPI, EntryRequest, Analytics } from '../services/api'
import CreateEntryRequestModal from '../components/CreateEntryRequestModal'
import EntryRequestCard from '../components/EntryRequestCard'

export default function LandlordDashboard() {
  const [requests, setRequests] = useState<EntryRequest[]>([])
  const [analytics, setAnalytics] = useState<Analytics | null>(null)
  const [filter, setFilter] = useState<string>('all')
  const [showCreateModal, setShowCreateModal] = useState(false)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    loadData()
  }, [filter])

  const loadData = async () => {
    try {
      setLoading(true)
      const filterStatus = filter === 'all' ? undefined : filter
      const [requestsRes, analyticsRes] = await Promise.all([
        entryRequestAPI.getAll(filterStatus),
        analyticsAPI.getAnalytics()
      ])
      setRequests(requestsRes.data)
      setAnalytics(analyticsRes.data)
    } catch (error) {
      console.error('Failed to load data:', error)
    } finally {
      setLoading(false)
    }
  }

  const handleApprove = async (id: number, comment?: string) => {
    try {
      await entryRequestAPI.approve(id, comment)
      loadData()
    } catch (error) {
      console.error('Failed to approve request:', error)
    }
  }

  const handleDeny = async (id: number, comment: string) => {
    try {
      await entryRequestAPI.deny(id, comment)
      loadData()
    } catch (error) {
      console.error('Failed to deny request:', error)
    }
  }

  const handleRevoke = async (id: number) => {
    try {
      await entryRequestAPI.revoke(id)
      loadData()
    } catch (error) {
      console.error('Failed to revoke QR code:', error)
    }
  }

  return (
    <div className="space-y-6">
      {/* Analytics Cards */}
      {analytics && (
        <div className="grid grid-cols-1 gap-5 sm:grid-cols-2 lg:grid-cols-4">
          <div className="bg-white overflow-hidden shadow rounded-lg">
            <div className="p-5">
              <div className="flex items-center">
                <div className="flex-1">
                  <dl>
                    <dt className="text-sm font-medium text-gray-500 truncate">Total Requests</dt>
                    <dd className="text-3xl font-semibold text-gray-900">{analytics.total_requests}</dd>
                  </dl>
                </div>
              </div>
            </div>
          </div>
          <div className="bg-white overflow-hidden shadow rounded-lg">
            <div className="p-5">
              <div className="flex items-center">
                <div className="flex-1">
                  <dl>
                    <dt className="text-sm font-medium text-gray-500 truncate">Pending</dt>
                    <dd className="text-3xl font-semibold text-yellow-600">{analytics.pending_requests}</dd>
                  </dl>
                </div>
              </div>
            </div>
          </div>
          <div className="bg-white overflow-hidden shadow rounded-lg">
            <div className="p-5">
              <div className="flex items-center">
                <div className="flex-1">
                  <dl>
                    <dt className="text-sm font-medium text-gray-500 truncate">Approved</dt>
                    <dd className="text-3xl font-semibold text-green-600">{analytics.approved_requests}</dd>
                  </dl>
                </div>
              </div>
            </div>
          </div>
          <div className="bg-white overflow-hidden shadow rounded-lg">
            <div className="p-5">
              <div className="flex items-center">
                <div className="flex-1">
                  <dl>
                    <dt className="text-sm font-medium text-gray-500 truncate">Recent Entries</dt>
                    <dd className="text-3xl font-semibold text-blue-600">{analytics.recent_entries}</dd>
                  </dl>
                </div>
              </div>
            </div>
          </div>
        </div>
      )}

      {/* Actions Bar */}
      <div className="flex justify-between items-center">
        <div>
          <button
            onClick={() => setShowCreateModal(true)}
            className="inline-flex items-center px-4 py-2 border border-transparent shadow-sm text-sm font-medium rounded-md text-white bg-indigo-600 hover:bg-indigo-700"
          >
            Create Entry Request
          </button>
        </div>
        <div className="flex space-x-2">
          {['all', 'pending', 'approved', 'denied'].map((status) => (
            <button
              key={status}
              onClick={() => setFilter(status)}
              className={`px-3 py-2 text-sm font-medium rounded-md ${
                filter === status
                  ? 'bg-indigo-100 text-indigo-700'
                  : 'text-gray-700 hover:bg-gray-100'
              }`}
            >
              {status.charAt(0).toUpperCase() + status.slice(1)}
            </button>
          ))}
        </div>
      </div>

      {/* Entry Requests List */}
      <div className="bg-white shadow overflow-hidden sm:rounded-md">
        {loading ? (
          <div className="p-8 text-center text-gray-500">Loading...</div>
        ) : requests.length === 0 ? (
          <div className="p-8 text-center text-gray-500">No entry requests found</div>
        ) : (
          <ul className="divide-y divide-gray-200">
            {requests.map((request) => (
              <EntryRequestCard
                key={request.id}
                request={request}
                onApprove={handleApprove}
                onDeny={handleDeny}
                onRevoke={handleRevoke}
              />
            ))}
          </ul>
        )}
      </div>

      {showCreateModal && (
        <CreateEntryRequestModal
          onClose={() => setShowCreateModal(false)}
          onSuccess={() => {
            setShowCreateModal(false)
            loadData()
          }}
        />
      )}
    </div>
  )
}
