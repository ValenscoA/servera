/**
 * A square of the image's centre, 256 pixels a side: what the server keeps as a logo (PNG) or a
 * person's picture (JPEG, which keeps a photograph well under the 256 KiB the server takes).
 */
export async function squareLogo(file: File, type: 'image/png' | 'image/jpeg' = 'image/png'): Promise<Blob> {
  const url = URL.createObjectURL(file)
  try {
    const img = new Image()
    img.src = url
    await img.decode()
    const side = Math.min(img.naturalWidth, img.naturalHeight)
    const canvas = document.createElement('canvas')
    canvas.width = canvas.height = 256
    const ctx = canvas.getContext('2d')
    if (!ctx || side === 0) throw new Error('unreadable')
    ctx.imageSmoothingQuality = 'high'
    ctx.drawImage(img, (img.naturalWidth - side) / 2, (img.naturalHeight - side) / 2, side, side, 0, 0, 256, 256)
    return await new Promise<Blob>((resolve, reject) => canvas.toBlob((b) => (b ? resolve(b) : reject(new Error('unreadable'))), type, 0.9))
  } catch {
    throw new Error('This image cannot be read. Choose a PNG, JPEG or WebP file.')
  } finally {
    URL.revokeObjectURL(url)
  }
}

