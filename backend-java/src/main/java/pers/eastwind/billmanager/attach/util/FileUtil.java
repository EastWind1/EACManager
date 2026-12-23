package pers.eastwind.billmanager.attach.util;

import lombok.extern.slf4j.Slf4j;
import org.apache.pdfbox.Loader;
import org.apache.pdfbox.pdmodel.PDDocument;
import org.apache.pdfbox.rendering.PDFRenderer;
import org.apache.pdfbox.text.PDFTextStripper;
import org.apache.tika.Tika;
import org.springframework.core.io.Resource;
import pers.eastwind.billmanager.attach.model.AttachType;
import pers.eastwind.billmanager.common.exception.BizException;
import pers.eastwind.billmanager.common.exception.FileOpException;

import javax.imageio.ImageIO;
import java.awt.image.BufferedImage;
import java.io.FileOutputStream;
import java.io.IOException;
import java.io.InputStream;
import java.nio.file.Files;
import java.nio.file.Path;
import java.nio.file.StandardCopyOption;
import java.util.regex.Pattern;
import java.util.stream.Stream;
import java.util.zip.ZipEntry;
import java.util.zip.ZipFile;
import java.util.zip.ZipOutputStream;

@Slf4j
public class FileUtil {
    private static final Pattern BAN_CHAR = Pattern.compile("[<>:\"/\\\\|?*]");
    private static final Tika TIKA = new Tika();

    /**
     * 校验文件名
     * <p>不能包含 <>:"/\|?* 以及单独..
     */
    public static void validName(String name) {
        if (name == null || name.isEmpty()) {
            throw new BizException("文件名为空");
        }
        if (BAN_CHAR.matcher(name).find()) {
            throw new BizException("文件名不能包含 <>:\"/\\|?*");
        }
        if ("..".equals(name)) {
            throw new BizException("文件名不能为 ..");
        }
    }


    /**
     * 根据魔数判断文件内容实际类型
     */
    private static AttachType getFileType(Path path) throws IOException {
        String mimeType;
        try (InputStream in = Files.newInputStream(path)) {
            mimeType = TIKA.detect(in);
        }
        return switch (mimeType) {
            case "application/pdf" -> AttachType.PDF;
            case "image/jpeg", "image/png", "image/gif" -> AttachType.IMAGE;
            case "application/msword" -> AttachType.WORD;
            case "application/vnd.ms-excel" -> AttachType.EXCEL;
            // tika-core 的魔数只能识别到 OOXML 容器，需按内部条目区分 Word / Excel
            case "application/x-tika-ooxml", "application/zip" -> detectOoxml(path);
            // 禁止可执行文件
            case "application/x-msdownload", "application/x-executable", "application/x-sh", "application/x-bat" ->
                    throw new FileOpException("不支持的文件类型: " + mimeType);
            default -> AttachType.OTHER;
        };
    }

    private static AttachType detectOoxml(Path path) {
        try (ZipFile zip = new ZipFile(path.toFile())) {
            var entries = zip.entries();
            while (entries.hasMoreElements()) {
                String name = entries.nextElement().getName();
                if ("word/document.xml".equals(name)) {
                    return AttachType.WORD;
                }
                if ("xl/workbook.xml".equals(name)) {
                    return AttachType.EXCEL;
                }
            }
        } catch (IOException ignored) {
            // 不是合法 zip 时按其他类型处理
        }
        return AttachType.OTHER;
    }

    /**
     * 只转换 PDF 的第一页。
     */
    public static void convertPDFToImage(Path source, Path target) {
        try (PDDocument document = Loader.loadPDF(source.toFile())) {
            if (document.getNumberOfPages() <= 0) {
                throw new IllegalArgumentException("PDF 文件为空");
            }
            PDFRenderer renderer = new PDFRenderer(document);
            BufferedImage image = renderer.renderImage(0);
            ImageIO.write(image, "png", target.toFile());
        } catch (IOException e) {
            throw new FileOpException("PDF 转图片失败", e);
        }
    }

    public static String[] extractPDFText(Path source) {
        try (PDDocument document = Loader.loadPDF(source.toFile())) {
            if (document.getNumberOfPages() <= 0) {
                throw new IllegalArgumentException("PDF 文件为空");
            }

            var extractor = new PDFTextStripper();
            String text = extractor.getText(document);
            if (text.isBlank()) {
                return new String[0];
            }
            return text.split("\r?\n");
        } catch (IOException e) {
            throw new FileOpException("PDF 文本提取失败", e);
        }
    }

    /**
     * 写入上传文件并返回按内容判定的类型。
     */
    public static AttachType save(Resource resource, Path target) {
        if (resource == null || !resource.exists()) {
            throw new FileOpException("禁止上传空文件");
        }
        try {
            Files.copy(resource.getInputStream(), target, StandardCopyOption.REPLACE_EXISTING);
            return getFileType(target);
        } catch (FileOpException e) {
            deleteQuietly(target);
            throw e;
        } catch (Exception e) {
            deleteQuietly(target);
            throw new FileOpException("上传文件失败", e);
        }
    }

    public static void deleteQuietly(Path path) {
        try {
            Files.deleteIfExists(path);
        } catch (IOException e) {
            log.error("删除附件文件失败: {}", path, e);
        }
    }

    public static Path zip(Path source, Path target) {
        if (source == null || !Files.exists(source)) {
            throw new FileOpException("源文件不存在");
        }
        if (target == null) {
            try {
                target = Files.createTempFile(null, ".zip");
            } catch (IOException e) {
                throw new FileOpException(e);
            }
        }
        try (ZipOutputStream zipOut = new ZipOutputStream(new FileOutputStream(target.toFile()))) {
            if (Files.isDirectory(source)) {
                try (Stream<Path> stream = Files.walk(source)) {
                    stream.filter(path -> !Files.isDirectory(path)).forEach(path -> {
                        String name = source.relativize(path).toString().replace("\\", "/");
                        ZipEntry zipEntry = new ZipEntry(name);
                        try {
                            zipOut.putNextEntry(zipEntry);
                            Files.copy(path, zipOut);
                            zipOut.closeEntry();
                        } catch (IOException e) {
                            throw new FileOpException("压缩文件失败", e);
                        }
                    });
                }
            } else {
                String name = source.getFileName().toString();
                ZipEntry zipEntry = new ZipEntry(name);
                zipOut.putNextEntry(zipEntry);
                Files.copy(source, zipOut);
                zipOut.closeEntry();
            }
        } catch (IOException e) {
            throw new FileOpException("压缩文件失败", e);
        }
        return target;
    }
}
