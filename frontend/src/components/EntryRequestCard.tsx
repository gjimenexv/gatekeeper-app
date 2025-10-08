import { useState } from 'react'
import { EntryRequest } from '../services/api'

interface Props {
  request: EntryRequest
  onApprove: (id: number, comment?: string) => void
  onDeny: (id: number, comment: string) => void
  onRevoke: (id: number) => void
}

export default function EntryRequestCard({ request, onApprove, onDeny, onRevoke }: Props) {
  const [showActions, setShowActions] = useState(false)
  const [comment, setComment] = useState('')
  const [action, setAction] = useState<'approve' | 'deny' | null>(null)

  const handleAction = () => {
    if (action === 'approve') {
      onApprove(request.id, comment || undefined)
    } else if (action === 'deny') {
      if (!comment) {
        alert('Please provide a reason for denial')
        return
      }
      onDeny(request.id, comment)
    }
    setAction(null)
    setComment('')
    setShowActions(false)
  }

  const statusColors = {
    pending: 'bg-yellow-100 text-yellow-800',
    approved: 'bg-green-100 text-green-800',
    denied: 'bg-red-100 text-red-800',
    revoked: 'bg-gray-100 text-gray-800'
  }

  return (
    <li className="px-4 py-4 sm:px-6">
      <div className="flex items-center justify-between">
        <div className="flex-1 min-w-0">
          <div className="flex items-center justify-between">
            <p className="text-sm font-medium text-indigo-600 truncate">
              {request.guest_name}
            </p>
            <div className="ml-2 flex-shrink-0 flex">
              <span className={`px-2 inline-flex text-xs leading-5 font-semibold rounded-full ${statusColors[request.status]}`}>
                {request.status}
              </span>
            </div>
          </div>
          <div className="mt-2 flex justify-between">
            <div className="sm:flex">
              <p className="flex items-center text-sm text-gray-500">
                {request.guest_email}
              </p>
              {request.guest_phone && (
                <p className="mt-2 flex items-center text-sm text-gray-500 sm:mt-0 sm:ml-6">
                  {request.guest_phone}
                </p>
              )}
            </div>
          </div>
          {request.purpose && (
            <p className="mt-2 text-sm text-gray-500">
              <strong>Purpose:</strong> {request.purpose}
            </p>
          )}
          <p className="mt-2 text-sm text-gray-500">
            <strong>Valid:</strong> {new Date(request.valid_from).toLocaleDateString()} - {new Date(request.valid_until).toLocaleDateString()}
          </p>
        </div>
      </div>

      {request.status === 'pending' && !action && (
        <div className="mt-4 flex space-x-2">
          <button
            onClick={() => setAction('approve')}
            className="inline-flex items-center px-3 py-2 border border-transparent text-sm leading-4 font-medium rounded-md text-white bg-green-600 hover:bg-green-700"
          >
            Approve
          </button>
          <button
            onClick={() => setAction('deny')}
            className="inline-flex items-center px-3 py-2 border border-gray-300 text-sm leading-4 font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50"
          >
            Deny
          </button>
        </div>
      )}

      {action && (
        <div className="mt-4 space-y-2">
          <textarea
            placeholder={action === 'deny' ? 'Reason for denial (required)' : 'Comments (optional)'}
            value={comment}
            onChange={(e) => setComment(e.target.value)}
            className="block w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm focus:ring-indigo-500 focus:border-indigo-500 sm:text-sm"
            rows={2}
          />
          <div className="flex space-x-2">
            <button
              onClick={handleAction}
              className="inline-flex items-center px-3 py-2 border border-transparent text-sm leading-4 font-medium rounded-md text-white bg-indigo-600 hover:bg-indigo-700"
            >
              Confirm {action}
            </button>
            <button
              onClick={() => {
                setAction(null)
                setComment('')
              }}
              className="inline-flex items-center px-3 py-2 border border-gray-300 text-sm leading-4 font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50"
            >
              Cancel
            </button>
          </div>
        </div>
      )}

      {request.status === 'approved' && request.qr_code && (
        <div className="mt-4">
          <div className="bg-gray-50 p-4 rounded-lg">
            <img
              src={`data:image/png;base64,${request.qr_code.image_base64}`}
              alt="QR Code"
              className="w-48 h-48 mx-auto"
            />
            <div className="mt-2 text-center text-sm text-gray-500">
              <p>Used: {request.qr_code.used_count} times</p>
              {request.qr_code.is_active && (
                <button
                  onClick={() => onRevoke(request.id)}
                  className="mt-2 text-red-600 hover:text-red-800"
                >
                  Revoke QR Code
                </button>
              )}
            </div>
          </div>
        </div>
      )}
    </li>
  )
}
