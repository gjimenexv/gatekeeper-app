import { useState } from 'react'
import { Link } from 'react-router-dom'
import { entryRequestAPI } from '../services/api'

export default function GuestRequest() {
  const [formData, setFormData] = useState({
    landlord_email: '',
    guest_name: '',
    guest_email: '',
    guest_phone: '',
    purpose: '',
    requested_date: ''
  })
  const [success, setSuccess] = useState(false)
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    setError('')
    setLoading(true)

    try {
      await entryRequestAPI.submitGuestRequest({
        ...formData,
        requested_date: new Date(formData.requested_date).toISOString()
      })
      setSuccess(true)
      setFormData({
        landlord_email: '',
        guest_name: '',
        guest_email: '',
        guest_phone: '',
        purpose: '',
        requested_date: ''
      })
    } catch (err: any) {
      setError(err.response?.data?.error || 'Failed to submit request')
    } finally {
      setLoading(false)
    }
  }

  const handleChange = (e: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement>) => {
    setFormData({
      ...formData,
      [e.target.name]: e.target.value
    })
  }

  return (
    <div className="min-h-screen flex items-center justify-center bg-gray-50 py-12 px-4 sm:px-6 lg:px-8">
      <div className="max-w-md w-full space-y-8">
        <div>
          <h2 className="mt-6 text-center text-3xl font-extrabold text-gray-900">
            Request Entry
          </h2>
          <p className="mt-2 text-center text-sm text-gray-600">
            Submit an entry request to a landlord
          </p>
        </div>

        {success ? (
          <div className="rounded-md bg-green-50 p-4">
            <div className="flex">
              <div className="flex-shrink-0">
                <svg className="h-5 w-5 text-green-400" viewBox="0 0 20 20" fill="currentColor">
                  <path fillRule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z" clipRule="evenodd" />
                </svg>
              </div>
              <div className="ml-3">
                <h3 className="text-sm font-medium text-green-800">
                  Request submitted successfully!
                </h3>
                <div className="mt-2 text-sm text-green-700">
                  <p>The landlord will review your request and notify you via email.</p>
                </div>
                <div className="mt-4">
                  <button
                    onClick={() => setSuccess(false)}
                    className="text-sm font-medium text-green-800 hover:text-green-700"
                  >
                    Submit another request
                  </button>
                </div>
              </div>
            </div>
          </div>
        ) : (
          <form className="mt-8 space-y-6" onSubmit={handleSubmit}>
            {error && (
              <div className="rounded-md bg-red-50 p-4">
                <p className="text-sm text-red-800">{error}</p>
              </div>
            )}

            <div className="space-y-4">
              <div>
                <label htmlFor="landlord_email" className="block text-sm font-medium text-gray-700">
                  Landlord Email *
                </label>
                <input
                  id="landlord_email"
                  name="landlord_email"
                  type="email"
                  required
                  className="mt-1 appearance-none block w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm placeholder-gray-400 focus:outline-none focus:ring-indigo-500 focus:border-indigo-500 sm:text-sm"
                  value={formData.landlord_email}
                  onChange={handleChange}
                />
              </div>

              <div>
                <label htmlFor="guest_name" className="block text-sm font-medium text-gray-700">
                  Your Name *
                </label>
                <input
                  id="guest_name"
                  name="guest_name"
                  type="text"
                  required
                  className="mt-1 appearance-none block w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm placeholder-gray-400 focus:outline-none focus:ring-indigo-500 focus:border-indigo-500 sm:text-sm"
                  value={formData.guest_name}
                  onChange={handleChange}
                />
              </div>

              <div>
                <label htmlFor="guest_email" className="block text-sm font-medium text-gray-700">
                  Your Email *
                </label>
                <input
                  id="guest_email"
                  name="guest_email"
                  type="email"
                  required
                  className="mt-1 appearance-none block w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm placeholder-gray-400 focus:outline-none focus:ring-indigo-500 focus:border-indigo-500 sm:text-sm"
                  value={formData.guest_email}
                  onChange={handleChange}
                />
              </div>

              <div>
                <label htmlFor="guest_phone" className="block text-sm font-medium text-gray-700">
                  Your Phone Number
                </label>
                <input
                  id="guest_phone"
                  name="guest_phone"
                  type="tel"
                  className="mt-1 appearance-none block w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm placeholder-gray-400 focus:outline-none focus:ring-indigo-500 focus:border-indigo-500 sm:text-sm"
                  value={formData.guest_phone}
                  onChange={handleChange}
                />
              </div>

              <div>
                <label htmlFor="requested_date" className="block text-sm font-medium text-gray-700">
                  Requested Entry Date & Time *
                </label>
                <input
                  id="requested_date"
                  name="requested_date"
                  type="datetime-local"
                  required
                  className="mt-1 appearance-none block w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm placeholder-gray-400 focus:outline-none focus:ring-indigo-500 focus:border-indigo-500 sm:text-sm"
                  value={formData.requested_date}
                  onChange={handleChange}
                />
              </div>

              <div>
                <label htmlFor="purpose" className="block text-sm font-medium text-gray-700">
                  Purpose of Visit
                </label>
                <textarea
                  id="purpose"
                  name="purpose"
                  rows={3}
                  className="mt-1 appearance-none block w-full px-3 py-2 border border-gray-300 rounded-md shadow-sm placeholder-gray-400 focus:outline-none focus:ring-indigo-500 focus:border-indigo-500 sm:text-sm"
                  value={formData.purpose}
                  onChange={handleChange}
                />
              </div>
            </div>

            <div>
              <button
                type="submit"
                disabled={loading}
                className="group relative w-full flex justify-center py-2 px-4 border border-transparent text-sm font-medium rounded-md text-white bg-indigo-600 hover:bg-indigo-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-indigo-500 disabled:opacity-50"
              >
                {loading ? 'Submitting...' : 'Submit Request'}
              </button>
            </div>

            <div className="text-center">
              <Link to="/login" className="text-sm text-indigo-600 hover:text-indigo-500">
                Already have an account? Sign in
              </Link>
            </div>
          </form>
        )}
      </div>
    </div>
  )
}
