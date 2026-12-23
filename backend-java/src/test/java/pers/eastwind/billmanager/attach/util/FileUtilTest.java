package pers.eastwind.billmanager.attach.util;

import org.junit.jupiter.api.DisplayName;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.io.TempDir;
import org.springframework.core.io.ByteArrayResource;
import pers.eastwind.billmanager.attach.model.AttachType;
import pers.eastwind.billmanager.common.exception.FileOpException;

import java.io.ByteArrayOutputStream;
import java.io.IOException;
import java.nio.charset.StandardCharsets;
import java.nio.file.Path;
import java.util.zip.ZipEntry;
import java.util.zip.ZipOutputStream;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

class FileUtilTest {

    @TempDir
    Path tempDir;

    @Test
    @DisplayName("无扩展名存储路径按内容魔数识别类型")
    void shouldDetectTypeByMagicWithoutExtension() throws IOException {
        Path pdf = tempDir.resolve("pdf-key");
        assertEquals(AttachType.PDF, FileUtil.save(resource("%PDF-1.7\n"), pdf));

        Path png = tempDir.resolve("png-key");
        byte[] pngBytes = new byte[]{(byte) 0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a};
        assertEquals(AttachType.IMAGE, FileUtil.save(resource(pngBytes), png));
    }

    @Test
    @DisplayName("伪造扩展名不改变可执行文件拒绝结果")
    void shouldRejectExecutableEvenWithPdfExtension() {
        Path target = tempDir.resolve("renamed.pdf");
        FileOpException ex = assertThrows(FileOpException.class,
                () -> FileUtil.save(resource("MZ\u0090\u0000fake".getBytes(StandardCharsets.ISO_8859_1)), target));
        assertTrue(ex.getMessage().contains("不支持的文件类型"));
    }

    @Test
    @DisplayName("OOXML 按内部条目区分 Word 与 Excel")
    void shouldDistinguishOoxmlByEntries() throws IOException {
        Path docx = tempDir.resolve("docx-key");
        assertEquals(AttachType.WORD, FileUtil.save(resource(zip("word/document.xml")), docx));

        Path xlsx = tempDir.resolve("xlsx-key");
        assertEquals(AttachType.EXCEL, FileUtil.save(resource(zip("xl/workbook.xml")), xlsx));
    }

    private static ByteArrayResource resource(String content) {
        return resource(content.getBytes(StandardCharsets.UTF_8));
    }

    private static ByteArrayResource resource(byte[] content) {
        return new ByteArrayResource(content);
    }

    private static byte[] zip(String entryName) throws IOException {
        ByteArrayOutputStream out = new ByteArrayOutputStream();
        try (ZipOutputStream zip = new ZipOutputStream(out)) {
            zip.putNextEntry(new ZipEntry("[Content_Types].xml"));
            zip.write("<Types/>".getBytes(StandardCharsets.UTF_8));
            zip.closeEntry();
            zip.putNextEntry(new ZipEntry(entryName));
            zip.write("<root/>".getBytes(StandardCharsets.UTF_8));
            zip.closeEntry();
        }
        return out.toByteArray();
    }
}
