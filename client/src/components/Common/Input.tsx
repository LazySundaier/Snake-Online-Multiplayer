import React from 'react'

interface InputProps extends React.InputHTMLAttributes<HTMLInputElement> {
  label?: string
  error?: string
}

export function Input({ label, error, className = '', ...props }: InputProps) {
  return (
    <div className="flex flex-col gap-1">
      {label && (
        <label className="text-[#00ff88] text-sm font-mono">
          {label}
        </label>
      )}
      <input
        className={`bg-transparent border border-[#00ff88] text-[#00ff88] px-3 py-2 font-mono 
          focus:outline-none focus:shadow-[0_0_10px_rgba(0,255,136,0.3)]
          placeholder:text-[#00ff8866] ${className}`}
        {...props}
      />
      {error && (
        <span className="text-[#ff0044] text-xs font-mono">{error}</span>
      )}
    </div>
  )
}
