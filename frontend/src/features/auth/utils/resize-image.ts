/**
 * Redimensiona e recomprime uma imagem no browser antes de a enviar.
 *
 * Uma fotografia de telemóvel tem vários megabytes e 4000px de lado; uma foto de perfil é mostrada
 * a 64px. Enviar o original é gastar a ligação de quem está a carregar e guardar na base de dados
 * uma imagem que ninguém vê nesse tamanho.
 *
 * O servidor recusa acima de 512 KB na mesma: isto é conveniência, não é a defesa. Se este código
 * falhar, o pedido é recusado com uma mensagem, e não aceite em silêncio.
 */

const MAX_DIMENSION = 512;
const JPEG_QUALITY = 0.85;

export async function resizeImageForAvatar(file: File): Promise<File> {
  // SVG e GIF não passam por canvas sem perderem o que os tornava interessantes — e o servidor
  // recusa-os de qualquer forma. Devolve-se o original para a mensagem de erro vir de lá.
  if (!file.type.startsWith("image/") || file.type === "image/svg+xml" || file.type === "image/gif") {
    return file;
  }

  const bitmap = await loadBitmap(file);

  const scale = Math.min(1, MAX_DIMENSION / Math.max(bitmap.width, bitmap.height));
  const width = Math.max(1, Math.round(bitmap.width * scale));
  const height = Math.max(1, Math.round(bitmap.height * scale));

  const canvas = document.createElement("canvas");
  canvas.width = width;
  canvas.height = height;

  const context = canvas.getContext("2d");
  if (!context) return file;

  context.drawImage(bitmap, 0, 0, width, height);
  if ("close" in bitmap) bitmap.close();

  const blob = await new Promise<Blob | null>((resolve) =>
    canvas.toBlob(resolve, "image/jpeg", JPEG_QUALITY),
  );
  if (!blob) return file;

  // Se a recompressão ficou maior do que o original, o original era melhor.
  if (blob.size >= file.size && file.size <= MAX_DIMENSION * 1024) {
    return file;
  }

  return new File([blob], "avatar.jpg", { type: "image/jpeg" });
}

async function loadBitmap(file: File): Promise<ImageBitmap | HTMLImageElement> {
  if (typeof createImageBitmap === "function") {
    try {
      return await createImageBitmap(file);
    } catch {
      // Cai para o caminho do <img>, que alguns browsers usam para formatos que o
      // createImageBitmap não aceita (HEIC em versões antigas, por exemplo).
    }
  }

  const url = URL.createObjectURL(file);
  try {
    return await new Promise<HTMLImageElement>((resolve, reject) => {
      const image = new Image();
      image.onload = () => resolve(image);
      image.onerror = () => reject(new Error("não foi possível ler a imagem"));
      image.src = url;
    });
  } finally {
    URL.revokeObjectURL(url);
  }
}
